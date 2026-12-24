package keluarga

// Operasi KK: pecah, gabung, pindah (seluruh anggota), ganti kepala.
//
// Aturan yang dijaga di semua operasi ("satu kepala per KK"):
//   - setiap KK selalu punya tepat satu anggota ber-SHDK Kepala (1) dan keluarga.kepala_penduduk_id menunjuk dia;
//   - kepala harus anggota KK itu sendiri dan berstatus hidup saat ditetapkan;
//   - anggota yang dipindahkan ke KK yang sudah punya kepala tidak pernah boleh membawa SHDK Kepala;
//   - KK yang ditinggalkan tidak pernah tersisa tanpa kepala (kepala lama tidak boleh ikut keluar saat pecah;
//     pada gabung seluruh anggotanya pindah lalu KK kosong dihapus).
//
// Seluruh langkah satu operasi berjalan dalam satu transaksi dengan row lock (FOR UPDATE) pada KK dan anggotanya,
// KK dikunci berurutan menurut id agar dua operasi bersamaan tidak saling deadlock.

import (
	"context"
	"errors"
	"net/http"
	"strconv"

	"github.com/erakependudukan/backend/internal/app"
	"github.com/erakependudukan/backend/internal/domain"
	"github.com/erakependudukan/backend/internal/httpx"
	"github.com/jackc/pgx/v5"
)

// opErr adalah kegagalan yang dipetakan ke respons HTTP tertentu; error lain menjadi 500.
type opErr struct {
	status int
	code   string
}

func (e *opErr) Error() string { return e.code }

func fail(status int, code string) error { return &opErr{status, code} }

func writeErr(w http.ResponseWriter, r *http.Request, err error) {
	var oe *opErr
	if errors.As(err, &oe) {
		httpx.Err(w, r, oe.status, oe.code)
		return
	}
	httpx.Err(w, r, 500, "internal_error")
}

// inTx menjalankan fn dalam satu transaksi; commit hanya bila fn sukses.
func (h *Handler) inTx(r *http.Request, fn func(ctx context.Context, tx pgx.Tx) error) error {
	ctx := r.Context()
	tx, err := h.DB.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if err = fn(ctx, tx); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

type kk struct {
	id      int64
	wilayah int
	noKK    string
	alamat  string
	kepala  *int64
}

// lockKK mengunci KK (urut id) dan mengembalikannya per id; id yang tak ditemukan -> 404.
func lockKK(ctx context.Context, tx pgx.Tx, ids ...int64) (map[int64]kk, error) {
	rows, err := tx.Query(ctx, `SELECT id, wilayah_id, no_kk, coalesce(alamat,''), kepala_penduduk_id
		FROM keluarga WHERE id = ANY($1) ORDER BY id FOR UPDATE`, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[int64]kk{}
	for rows.Next() {
		var k kk
		if err = rows.Scan(&k.id, &k.wilayah, &k.noKK, &k.alamat, &k.kepala); err != nil {
			return nil, err
		}
		out[k.id] = k
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	for _, id := range ids {
		if _, ok := out[id]; !ok {
			return nil, fail(404, "keluarga_not_found")
		}
	}
	return out, nil
}

type anggotaKK struct {
	hidup bool
	shdk  int
}

// lockAnggota mengunci semua anggota KK (semua status dasar, termasuk yang sudah meninggal/pindah).
func lockAnggota(ctx context.Context, tx pgx.Tx, kid int64) (map[int64]anggotaKK, error) {
	rows, err := tx.Query(ctx, `SELECT id, status_dasar::text='hidup', coalesce(hubungan_keluarga,0)
		FROM penduduk WHERE keluarga_id=$1 ORDER BY id FOR UPDATE`, kid)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[int64]anggotaKK{}
	for rows.Next() {
		var id int64
		var a anggotaKK
		if err = rows.Scan(&id, &a.hidup, &a.shdk); err != nil {
			return nil, err
		}
		out[id] = a
	}
	return out, rows.Err()
}

// cekAnggotaIn memvalidasi daftar {penduduk_id, hubungan}: id unik, bukan `kecuali`, SHDK 2..11 (tak boleh kepala).
func cekAnggotaIn(list []anggotaIn, kecuali int64) bool {
	seen := map[int64]bool{}
	for _, a := range list {
		if a.PendudukID == 0 || a.PendudukID == kecuali || seen[a.PendudukID] ||
			!validSHDK(a.HubunganKeluarga) || a.HubunganKeluarga == domain.SHDKKepala {
			return false
		}
		seen[a.PendudukID] = true
	}
	return true
}

// snapshotKK menyimpan KK + riwayatnya (log_keluarga ikut terhapus saat KK dihapus) untuk audit.
func snapshotKK(ctx context.Context, tx pgx.Tx, id int64, extra map[string]any) (map[string]any, error) {
	var snap map[string]any
	err := tx.QueryRow(ctx, `SELECT to_jsonb(k) || jsonb_build_object('log',
			(SELECT coalesce(jsonb_agg(to_jsonb(l) ORDER BY l.id), '[]'::jsonb) FROM log_keluarga l WHERE l.keluarga_id=k.id))
		FROM keluarga k WHERE k.id=$1`, id).Scan(&snap)
	if err != nil {
		return nil, err
	}
	for k, v := range extra {
		snap[k] = v
	}
	return snap, nil
}

// ------------------------------------------------------------------------------------------------ ganti kepala

// gantiKepala menetapkan `baru` sebagai kepala: pemegang SHDK Kepala saat ini turun menjadi shdkLama.
// Pemegang lama dicari lewat SHDK (bukan hanya kolom keluarga) sehingga indeks unik "satu kepala" tak pernah dilanggar.
func (h *Handler) gantiKepala(ctx context.Context, tx pgx.Tx, r *http.Request, k kk, baru int64, shdkLama int) error {
	if _, err := tx.Exec(ctx, "UPDATE penduduk SET hubungan_keluarga=$1, updated_at=now() WHERE keluarga_id=$2 AND hubungan_keluarga=$3",
		shdkLama, k.id, domain.SHDKKepala); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, "UPDATE penduduk SET hubungan_keluarga=$1, updated_at=now() WHERE id=$2 AND keluarga_id=$3",
		domain.SHDKKepala, baru, k.id); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, "UPDATE keluarga SET kepala_penduduk_id=$1, updated_at=now() WHERE id=$2", baru, k.id); err != nil {
		return err
	}
	d := map[string]any{"ke": baru, "hubungan_lama": shdkLama}
	if k.kepala != nil {
		d["dari"] = *k.kepala
	}
	return h.logKeluarga(r, tx, k.id, domain.PKKepalaBerganti, &baru, d)
}

type gantiKepalaIn struct {
	PendudukID int64 `json:"penduduk_id"`
	// HubunganKepalaLama: SHDK baru bagi kepala lama (2..11); 0 = Lainnya.
	HubunganKepalaLama int `json:"hubungan_kepala_lama"`
}

// GantiKepala: POST /keluarga/{id}/ganti-kepala.
func (h *Handler) GantiKepala(w http.ResponseWriter, r *http.Request) {
	kid, ok := app.IDParam(r, "id")
	var in gantiKepalaIn
	if !ok || httpx.Decode(r, &in) != nil || in.PendudukID == 0 {
		httpx.Err(w, r, 422, "anggota_required")
		return
	}
	if in.HubunganKepalaLama == 0 {
		in.HubunganKepalaLama = domain.SHDKLainnya
	}
	if !validSHDK(in.HubunganKepalaLama) || in.HubunganKepalaLama == domain.SHDKKepala {
		httpx.Err(w, r, 422, "shdk_invalid")
		return
	}
	err := h.inTx(r, func(ctx context.Context, tx pgx.Tx) error {
		kels, err := lockKK(ctx, tx, kid)
		if err != nil {
			return err
		}
		k := kels[kid]
		mem, err := lockAnggota(ctx, tx, kid)
		if err != nil {
			return err
		}
		a, ada := mem[in.PendudukID]
		switch {
		case !ada:
			return fail(404, "anggota_not_found")
		case a.shdk == domain.SHDKKepala:
			return fail(422, "already_head")
		case !a.hidup:
			return fail(422, "penduduk_not_alive")
		}
		return h.gantiKepala(ctx, tx, r, k, in.PendudukID, in.HubunganKepalaLama)
	})
	if err != nil {
		writeErr(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ------------------------------------------------------------------------------------------------ pindah

type pindahIn struct {
	WilayahID int     `json:"wilayah_id"`
	Alamat    *string `json:"alamat"` // nil = alamat tetap
}

// Pindah: POST /keluarga/{id}/pindah — seluruh anggota KK ikut pindah ke RT lain (dan/atau alamat berubah).
func (h *Handler) Pindah(w http.ResponseWriter, r *http.Request) {
	kid, ok := app.IDParam(r, "id")
	var in pindahIn
	if !ok || httpx.Decode(r, &in) != nil {
		httpx.Err(w, r, 400, "bad_request")
		return
	}
	if !h.cekRT(r, in.WilayahID) {
		httpx.Err(w, r, 422, "pick_rt")
		return
	}
	err := h.inTx(r, func(ctx context.Context, tx pgx.Tx) error {
		kels, err := lockKK(ctx, tx, kid)
		if err != nil {
			return err
		}
		k := kels[kid]
		alamat := k.alamat
		if in.Alamat != nil {
			alamat = *in.Alamat
		}
		if k.wilayah == in.WilayahID && alamat == k.alamat {
			return fail(422, "pindah_nothing")
		}
		if _, err = tx.Exec(ctx, "UPDATE keluarga SET wilayah_id=$1, alamat=nullif($2,''), updated_at=now() WHERE id=$3", in.WilayahID, alamat, kid); err != nil {
			return err
		}
		if _, err = tx.Exec(ctx, "UPDATE penduduk SET wilayah_id=$1, updated_at=now() WHERE keluarga_id=$2", in.WilayahID, kid); err != nil {
			return err
		}
		if err = h.logKeluarga(r, tx, kid, domain.PKPindahWilayah, nil, map[string]any{"dari": k.wilayah, "ke": in.WilayahID}); err != nil {
			return err
		}
		lama, baru := app.Diff(map[string]any{"wilayah_id": k.wilayah, "alamat": k.alamat}, map[string]any{"wilayah_id": in.WilayahID, "alamat": alamat}, nil, nil)
		return app.Audit(ctx, tx, "pindah", "keluarga", strconv.FormatInt(kid, 10), map[string]any{"lama": lama, "baru": baru})
	})
	if err != nil {
		writeErr(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ------------------------------------------------------------------------------------------------ pecah

type pecahIn struct {
	NoKK             string      `json:"no_kk"`              // No. KK baru
	WilayahID        int         `json:"wilayah_id"`         // 0 = sama dengan KK asal
	Alamat           string      `json:"alamat"`             // kosong = sama dengan KK asal
	KepalaPendudukID int64       `json:"kepala_penduduk_id"` // kepala KK baru (anggota KK asal)
	Anggota          []anggotaIn `json:"anggota"`            // anggota lain yang ikut, beserta SHDK terhadap kepala baru
}

// Pecah: POST /keluarga/{id}/pecah — memindahkan sebagian anggota ke KK baru. Kepala KK asal tetap di KK asal.
func (h *Handler) Pecah(w http.ResponseWriter, r *http.Request) {
	kid, ok := app.IDParam(r, "id")
	var in pecahIn
	if !ok || httpx.Decode(r, &in) != nil || !domain.ReDigits16.MatchString(in.NoKK) || in.KepalaPendudukID == 0 ||
		!cekAnggotaIn(in.Anggota, in.KepalaPendudukID) {
		httpx.Err(w, r, 422, "pecah_input_invalid")
		return
	}
	if in.WilayahID != 0 && !h.cekRT(r, in.WilayahID) {
		httpx.Err(w, r, 422, "pick_rt")
		return
	}
	var baruID int64
	err := h.inTx(r, func(ctx context.Context, tx pgx.Tx) error {
		kels, err := lockKK(ctx, tx, kid)
		if err != nil {
			return err
		}
		asal := kels[kid]
		mem, err := lockAnggota(ctx, tx, kid)
		if err != nil {
			return err
		}
		pindah := append([]anggotaIn{{PendudukID: in.KepalaPendudukID, HubunganKeluarga: domain.SHDKKepala}}, in.Anggota...)
		for _, a := range pindah {
			m, ada := mem[a.PendudukID]
			switch {
			case !ada:
				return fail(404, "anggota_not_found")
			case !m.hidup:
				return fail(422, "penduduk_not_alive")
			case m.shdk == domain.SHDKKepala || (asal.kepala != nil && *asal.kepala == a.PendudukID):
				return fail(422, "pecah_head_stays")
			}
		}
		wid, alamat := in.WilayahID, in.Alamat
		if wid == 0 {
			wid = asal.wilayah
		}
		if alamat == "" {
			alamat = asal.alamat
		}
		err = tx.QueryRow(ctx, `INSERT INTO keluarga(no_kk,kepala_penduduk_id,wilayah_id,alamat) VALUES($1,$2,$3,nullif($4,'')) RETURNING id`,
			in.NoKK, in.KepalaPendudukID, wid, alamat).Scan(&baruID)
		if app.IsUnique(err) {
			return fail(409, "nokk_taken")
		}
		if err != nil {
			return err
		}
		for _, a := range pindah {
			if _, err = tx.Exec(ctx, "UPDATE penduduk SET keluarga_id=$1, hubungan_keluarga=$2, wilayah_id=$3, updated_at=now() WHERE id=$4",
				baruID, a.HubunganKeluarga, wid, a.PendudukID); err != nil {
				return err
			}
			pid := a.PendudukID
			if err = h.logKeluarga(r, tx, kid, domain.PKAnggotaKeluar, &pid, map[string]any{"pecah_ke": baruID}); err != nil {
				return err
			}
			if a.PendudukID == in.KepalaPendudukID {
				err = h.logKeluarga(r, tx, baruID, domain.PKKeluargaBaru, &pid, map[string]any{"no_kk": in.NoKK, "wilayah_id": wid, "pecah_dari": kid})
			} else {
				err = h.logKeluarga(r, tx, baruID, domain.PKAnggotaMasuk, &pid, map[string]any{"hubungan": a.HubunganKeluarga, "pecah_dari": kid})
			}
			if err != nil {
				return err
			}
		}
		if err = h.logKeluarga(r, tx, kid, domain.PKPecah, nil, map[string]any{"ke": baruID, "no_kk": in.NoKK, "jumlah": len(pindah)}); err != nil {
			return err
		}
		if err = app.Audit(ctx, tx, "pecah", "keluarga", strconv.FormatInt(kid, 10), map[string]any{"ke": baruID, "no_kk": in.NoKK, "jumlah": len(pindah)}); err != nil {
			return err
		}
		return app.Audit(ctx, tx, "pecah_baru", "keluarga", strconv.FormatInt(baruID, 10), map[string]any{"dari": kid, "no_kk_asal": asal.noKK})
	})
	if err != nil {
		writeErr(w, r, err)
		return
	}
	httpx.JSON(w, 201, map[string]any{"id": baruID})
}

// ------------------------------------------------------------------------------------------------ gabung

type gabungIn struct {
	KeKeluargaID int64 `json:"ke_keluarga_id"`
	// Anggota wajib memuat SEMUA anggota KK asal (termasuk kepala lamanya) dengan SHDK barunya di KK tujuan.
	// Kepala KK tujuan tidak berubah; ganti kepala dilakukan terpisah bila perlu.
	Anggota []anggotaIn `json:"anggota"`
}

// Gabung: POST /keluarga/{id}/gabung — seluruh anggota KK asal pindah ke KK tujuan, KK asal dihapus (snapshot ke audit).
func (h *Handler) Gabung(w http.ResponseWriter, r *http.Request) {
	kid, ok := app.IDParam(r, "id")
	var in gabungIn
	if !ok || httpx.Decode(r, &in) != nil || in.KeKeluargaID == 0 || len(in.Anggota) == 0 || !cekAnggotaIn(in.Anggota, 0) {
		httpx.Err(w, r, 422, "gabung_input_invalid")
		return
	}
	if in.KeKeluargaID == kid {
		httpx.Err(w, r, 422, "gabung_same")
		return
	}
	err := h.inTx(r, func(ctx context.Context, tx pgx.Tx) error {
		kels, err := lockKK(ctx, tx, kid, in.KeKeluargaID)
		if err != nil {
			return err
		}
		asal, tujuan := kels[kid], kels[in.KeKeluargaID]
		if tujuan.kepala == nil {
			return fail(422, "gabung_target_headless")
		}
		mem, err := lockAnggota(ctx, tx, kid)
		if err != nil {
			return err
		}
		if len(mem) != len(in.Anggota) {
			return fail(422, "gabung_members_mismatch")
		}
		for _, a := range in.Anggota {
			if _, ada := mem[a.PendudukID]; !ada {
				return fail(422, "gabung_members_mismatch")
			}
		}
		for _, a := range in.Anggota {
			pid := a.PendudukID
			if _, err = tx.Exec(ctx, "UPDATE penduduk SET keluarga_id=$1, hubungan_keluarga=$2, wilayah_id=$3, updated_at=now() WHERE id=$4",
				tujuan.id, a.HubunganKeluarga, tujuan.wilayah, pid); err != nil {
				return err
			}
			if err = h.logKeluarga(r, tx, tujuan.id, domain.PKAnggotaMasuk, &pid, map[string]any{"hubungan": a.HubunganKeluarga, "gabung_dari": kid}); err != nil {
				return err
			}
		}
		if err = h.logKeluarga(r, tx, tujuan.id, domain.PKGabung, nil, map[string]any{"dari": kid, "no_kk": asal.noKK, "jumlah": len(in.Anggota)}); err != nil {
			return err
		}
		// KK asal kini kosong: simpan snapshot + riwayatnya (log ikut terhapus oleh ON DELETE CASCADE), lalu hapus.
		snap, err := snapshotKK(ctx, tx, kid, map[string]any{"gabung_ke": tujuan.id})
		if err != nil {
			return err
		}
		if err = app.Audit(ctx, tx, "gabung", "keluarga", strconv.FormatInt(kid, 10), snap); err != nil {
			return err
		}
		if err = app.Audit(ctx, tx, "gabung_masuk", "keluarga", strconv.FormatInt(tujuan.id, 10),
			map[string]any{"dari": kid, "no_kk_asal": asal.noKK, "jumlah": len(in.Anggota)}); err != nil {
			return err
		}
		if _, err = tx.Exec(ctx, "UPDATE keluarga SET kepala_penduduk_id=NULL WHERE id=$1", kid); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, "DELETE FROM keluarga WHERE id=$1", kid)
		return err
	})
	if err != nil {
		writeErr(w, r, err)
		return
	}
	httpx.JSON(w, 200, map[string]any{"id": in.KeKeluargaID})
}
