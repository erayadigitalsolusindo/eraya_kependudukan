package keluarga

import (
	"encoding/json"
	"github.com/erakependudukan/backend/internal/tenant"
	"net/http"
	"strconv"

	"github.com/erakependudukan/backend/internal/app"
	"github.com/erakependudukan/backend/internal/auth"
	"github.com/erakependudukan/backend/internal/crypt"
	"github.com/erakependudukan/backend/internal/domain"
	"github.com/erakependudukan/backend/internal/httpx"
	"github.com/jackc/pgx/v5"
)

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	page, _ := strconv.Atoi(q.Get("page"))
	if page < 1 {
		page = 1
	}
	const size = 20
	cari := "%" + q.Get("cari") + "%"
	const from = `FROM keluarga k
		LEFT JOIN penduduk kp ON kp.id=k.kepala_penduduk_id
		JOIN wilayah rt ON rt.id=k.wilayah_id
		WHERE (k.no_kk LIKE $1 OR kp.nama ILIKE $1)`
	var total int
	h.DB.QueryRow(r.Context(), "SELECT count(*) "+from, cari).Scan(&total)
	rows, err := h.DB.Query(r.Context(), `SELECT k.id, k.no_kk, coalesce(kp.nama,''), coalesce(kp.nik,''), coalesce(k.alamat,''),
		k.wilayah_id, `+wilayahPath("rt")+`, (SELECT count(*) FROM penduduk p WHERE p.keluarga_id=k.id AND p.status_dasar='hidup')
		`+from+` ORDER BY k.no_kk LIMIT $2 OFFSET $3`, cari, size, (page-1)*size)
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	defer rows.Close()
	data := []map[string]any{}
	for rows.Next() {
		var id int64
		var wid, jml int
		var noKK, kepala, nik, alamat, path string
		if err := rows.Scan(&id, &noKK, &kepala, &nik, &alamat, &wid, &path, &jml); err != nil {
			httpx.Err(w, r, 500, "internal_error")
			return
		}
		data = append(data, map[string]any{"id": id, "no_kk": noKK, "kepala": kepala, "nik_kepala": nik, "alamat": alamat,
			"wilayah_id": wid, "wilayah": path, "jumlah_anggota": jml})
	}
	httpx.JSON(w, 200, map[string]any{"data": data, "total": total, "page": page, "size": size})
}

// wilayahPath menyusun teks "Dusun / RW / RT" dari alias tabel wilayah level RT.
func wilayahPath(alias string) string {
	return `(SELECT string_agg(x.nama, ' / ' ORDER BY x.level) FROM wilayah x
		WHERE x.id=` + alias + `.id OR x.id=` + alias + `.parent_id
		OR x.id=(SELECT parent_id FROM wilayah y WHERE y.id=` + alias + `.parent_id))`
}

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	id, ok := app.IDParam(r, "id")
	if !ok {
		httpx.Err(w, r, 400, "invalid_id")
		return
	}
	var (
		noKK, alamat, path string
		wid                int
		kepala             *int64
	)
	err := h.DB.QueryRow(r.Context(), `SELECT k.no_kk, coalesce(k.alamat,''), k.wilayah_id, k.kepala_penduduk_id, `+wilayahPath("rt")+`
		FROM keluarga k JOIN wilayah rt ON rt.id=k.wilayah_id WHERE k.id=$1`, id).Scan(&noKK, &alamat, &wid, &kepala, &path)
	if err == pgx.ErrNoRows {
		httpx.Err(w, r, 404, "keluarga_not_found")
		return
	}
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	rows, err := h.DB.Query(r.Context(), `SELECT p.id, p.nik, p.nama, p.jenis_kelamin::text, p.tanggal_lahir::text, coalesce(p.hubungan_keluarga,0), p.status_dasar::text,
		coalesce(p.tempat_lahir,''), coalesce(p.agama,0), coalesce(p.pendidikan,0), coalesce(p.pekerjaan,0), coalesce(p.status_kawin,0),
		coalesce(d.golongan_darah,0), coalesce(p.warga_negara,0), coalesce(d.nama_ayah,''), coalesce(d.nama_ibu,''),
		coalesce(d.dokumen_paspor,''), coalesce(d.dokumen_kitas,''),
		coalesce(d.tanggal_perkawinan::text,''), coalesce(d.tanggal_perceraian::text,'')
		FROM penduduk p LEFT JOIN penduduk_detail d ON d.penduduk_id=p.id WHERE p.keluarga_id=$1 ORDER BY coalesce(p.hubungan_keluarga,99), p.tanggal_lahir`, id)
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	defer rows.Close()
	anggota := []map[string]any{}
	for rows.Next() {
		var pid int64
		var shdk, agama, pend, kerja, kawin, gol, wn int
		var nik, nama, jk, tgl, sd, tempat, ayah, ibu, paspor, kitas, tglKawin, tglCerai string
		if err := rows.Scan(&pid, &nik, &nama, &jk, &tgl, &shdk, &sd, &tempat, &agama, &pend, &kerja, &kawin, &gol, &wn, &ayah, &ibu, &paspor, &kitas, &tglKawin, &tglCerai); err != nil {
			httpx.Err(w, r, 500, "internal_error")
			return
		}
		anggota = append(anggota, map[string]any{"id": pid, "nik": nik, "nama": nama, "jenis_kelamin": jk, "tanggal_lahir": tgl,
			"hubungan_keluarga": shdk, "status_dasar": sd, "tempat_lahir": tempat, "agama": agama, "pendidikan": pend, "pekerjaan": kerja,
			"status_kawin": kawin, "golongan_darah": gol, "warga_negara": wn, "nama_ayah": ayah, "nama_ibu": ibu,
			"no_paspor": crypt.DecryptField(nik, paspor), "no_kitas": crypt.DecryptField(nik, kitas), "tanggal_perkawinan": tglKawin, "tanggal_perceraian": tglCerai})
	}
	// Kop kartu: desa/kecamatan/kabupaten/provinsi + RT & RW (dari hierarki wilayah).
	var desa, kec, kab, prov, rtNama, rwNama, dusun, tglCetak string
	h.DB.QueryRow(r.Context(), `SELECT coalesce(d.nama_desa,''), coalesce(d.kecamatan,''), coalesce(d.kabupaten,''), coalesce(d.provinsi,''),
		rt.nama, coalesce(rw.nama,''), coalesce(dsn.nama,''), coalesce(k.tgl_cetak_kk::text,'')
		FROM keluarga k JOIN wilayah rt ON rt.id=k.wilayah_id
		LEFT JOIN wilayah rw ON rw.id=rt.parent_id LEFT JOIN wilayah dsn ON dsn.id=rw.parent_id
		JOIN desa d ON d.id=k.desa_id WHERE k.id=$1`, id).Scan(&desa, &kec, &kab, &prov, &rtNama, &rwNama, &dusun, &tglCetak)
	httpx.JSON(w, 200, map[string]any{"id": id, "no_kk": noKK, "alamat": alamat, "wilayah_id": wid, "wilayah": path,
		"kepala_penduduk_id": kepala, "anggota": anggota, "tgl_cetak_kk": tglCetak,
		"kop": map[string]any{"desa": desa, "kecamatan": kec, "kabupaten": kab, "provinsi": prov, "rt": rtNama, "rw": rwNama, "dusun": dusun}})
}

type keluargaIn struct {
	NoKK             string `json:"no_kk"`
	WilayahID        int    `json:"wilayah_id"`
	Alamat           string `json:"alamat"`
	KepalaPendudukID int64  `json:"kepala_penduduk_id"`
}

// cekRT memastikan wilayah_id adalah RT (level 3).
func (h *Handler) cekRT(r *http.Request, id int) bool {
	var lvl int
	return h.DB.QueryRow(r.Context(), "SELECT level FROM wilayah WHERE id=$1", id).Scan(&lvl) == nil && lvl == 3
}

// logKeluarga menulis peristiwa keluarga; detail (boleh nil) berisi rincian mis. {"dari":..,"ke":..}.
func (h *Handler) logKeluarga(r *http.Request, tx pgx.Tx, kid int64, kode int, pid *int64, detail map[string]any) error {
	if detail == nil {
		detail = map[string]any{}
	}
	// tanggal peristiwa = hari ini menurut zona desa (bukan current_date UTC database)
	_, err := tx.Exec(r.Context(), `INSERT INTO log_keluarga(keluarga_id,kode_peristiwa,tgl_peristiwa,penduduk_id,detail,created_by)
		VALUES($1,$2,$3,$4,$5,$6)`, kid, kode, tenant.Today(r.Context()), pid, detail, auth.From(r.Context()).UserID)
	return err
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var in keluargaIn
	if httpx.Decode(r, &in) != nil {
		httpx.Err(w, r, 400, "bad_request")
		return
	}
	if !domain.ReDigits16.MatchString(in.NoKK) || in.KepalaPendudukID == 0 {
		httpx.Err(w, r, 422, "keluarga_input_invalid")
		return
	}
	if !h.cekRT(r, in.WilayahID) {
		httpx.Err(w, r, 422, "pick_rt")
		return
	}
	tx, err := h.DB.Begin(r.Context())
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	defer tx.Rollback(r.Context())

	var sudah *int64
	var status string
	err = tx.QueryRow(r.Context(), "SELECT keluarga_id, status_dasar::text FROM penduduk WHERE id=$1 FOR UPDATE", in.KepalaPendudukID).Scan(&sudah, &status)
	if err != nil || status != "hidup" {
		httpx.Err(w, r, 422, "penduduk_not_alive")
		return
	}
	if sudah != nil {
		httpx.Err(w, r, 409, "penduduk_in_keluarga")
		return
	}
	var kid int64
	err = tx.QueryRow(r.Context(), `INSERT INTO keluarga(no_kk,kepala_penduduk_id,wilayah_id,alamat) VALUES($1,$2,$3,nullif($4,'')) RETURNING id`,
		in.NoKK, in.KepalaPendudukID, in.WilayahID, in.Alamat).Scan(&kid)
	if app.IsUnique(err) {
		httpx.Err(w, r, 409, "nokk_taken")
		return
	}
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	if _, err = tx.Exec(r.Context(), "UPDATE penduduk SET keluarga_id=$1, hubungan_keluarga=$2, wilayah_id=$3, updated_at=now() WHERE id=$4",
		kid, domain.SHDKKepala, in.WilayahID, in.KepalaPendudukID); err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	if err = h.logKeluarga(r, tx, kid, domain.PKKeluargaBaru, &in.KepalaPendudukID, map[string]any{"no_kk": in.NoKK, "wilayah_id": in.WilayahID}); err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	if err = tx.Commit(r.Context()); err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	httpx.JSON(w, 201, map[string]any{"id": kid})
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	id, ok := app.IDParam(r, "id")
	var in keluargaIn
	if !ok || httpx.Decode(r, &in) != nil || !domain.ReDigits16.MatchString(in.NoKK) {
		httpx.Err(w, r, 422, "nokk_required")
		return
	}
	if !h.cekRT(r, in.WilayahID) {
		httpx.Err(w, r, 422, "pick_rt")
		return
	}
	tx, err := h.DB.Begin(r.Context())
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	defer tx.Rollback(r.Context())
	var oldW int
	var oldNoKK, oldAlamat string
	if err = tx.QueryRow(r.Context(), "SELECT wilayah_id, no_kk, coalesce(alamat,'') FROM keluarga WHERE id=$1 FOR UPDATE", id).Scan(&oldW, &oldNoKK, &oldAlamat); err != nil {
		httpx.Err(w, r, 404, "keluarga_not_found")
		return
	}
	if _, err = tx.Exec(r.Context(), "UPDATE keluarga SET no_kk=$1, wilayah_id=$2, alamat=nullif($3,''), updated_at=now() WHERE id=$4",
		in.NoKK, in.WilayahID, in.Alamat, id); err != nil {
		if app.IsUnique(err) {
			httpx.Err(w, r, 409, "nokk_taken")
			return
		}
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	if oldW != in.WilayahID { // pindah wilayah: seluruh anggota ikut
		if _, err = tx.Exec(r.Context(), "UPDATE penduduk SET wilayah_id=$1, updated_at=now() WHERE keluarga_id=$2", in.WilayahID, id); err != nil {
			httpx.Err(w, r, 500, "internal_error")
			return
		}
		if err = h.logKeluarga(r, tx, id, domain.PKPindahWilayah, nil, map[string]any{"dari": oldW, "ke": in.WilayahID}); err != nil {
			httpx.Err(w, r, 500, "internal_error")
			return
		}
	}
	if oldNoKK != in.NoKK {
		if err = h.logKeluarga(r, tx, id, domain.PKNoKKUbah, nil, map[string]any{"dari": oldNoKK, "ke": in.NoKK}); err != nil {
			httpx.Err(w, r, 500, "internal_error")
			return
		}
	}
	lama, baru := app.Diff(
		map[string]any{"no_kk": oldNoKK, "wilayah_id": oldW, "alamat": oldAlamat},
		map[string]any{"no_kk": in.NoKK, "wilayah_id": in.WilayahID, "alamat": in.Alamat}, nil, nil)
	if len(lama) > 0 {
		if err = app.Audit(r.Context(), tx, "update", "keluarga", strconv.FormatInt(id, 10), map[string]any{"lama": lama, "baru": baru}); err != nil {
			httpx.Err(w, r, 500, "internal_error")
			return
		}
	}
	if err = tx.Commit(r.Context()); err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	id, ok := app.IDParam(r, "id")
	if !ok {
		httpx.Err(w, r, 400, "invalid_id")
		return
	}
	tx, err := h.DB.Begin(r.Context())
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	defer tx.Rollback(r.Context())
	var n int
	tx.QueryRow(r.Context(), "SELECT count(*) FROM penduduk WHERE keluarga_id=$1", id).Scan(&n)
	if n > 1 {
		httpx.Err(w, r, 409, "keluarga_has_members")
		return
	}
	// Hapus KK menghapus log_keluarga-nya (ON DELETE CASCADE): simpan snapshot KK + riwayatnya ke audit_log dulu.
	var snap []byte
	if err = tx.QueryRow(r.Context(), `SELECT to_jsonb(k) || jsonb_build_object('log',
			(SELECT coalesce(jsonb_agg(to_jsonb(l) ORDER BY l.id), '[]'::jsonb) FROM log_keluarga l WHERE l.keluarga_id=k.id))
		FROM keluarga k WHERE k.id=$1`, id).Scan(&snap); err != nil {
		httpx.Err(w, r, 404, "keluarga_not_found")
		return
	}
	if err = app.Audit(r.Context(), tx, "hapus", "keluarga", strconv.FormatInt(id, 10), json.RawMessage(snap)); err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	tx.Exec(r.Context(), "UPDATE keluarga SET kepala_penduduk_id=NULL WHERE id=$1", id)
	tx.Exec(r.Context(), "UPDATE penduduk SET keluarga_id=NULL, hubungan_keluarga=NULL, updated_at=now() WHERE keluarga_id=$1", id)
	tag, err := tx.Exec(r.Context(), "DELETE FROM keluarga WHERE id=$1", id)
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	if tag.RowsAffected() == 0 {
		httpx.Err(w, r, 404, "keluarga_not_found")
		return
	}
	if err = tx.Commit(r.Context()); err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

type anggotaIn struct {
	PendudukID       int64 `json:"penduduk_id"`
	HubunganKeluarga int   `json:"hubungan_keluarga"`
}

func validSHDK(v int) bool { return v >= 1 && v <= 11 }

func (h *Handler) AnggotaAdd(w http.ResponseWriter, r *http.Request) {
	kid, ok := app.IDParam(r, "id")
	var in anggotaIn
	if !ok || httpx.Decode(r, &in) != nil || in.PendudukID == 0 || !validSHDK(in.HubunganKeluarga) {
		httpx.Err(w, r, 422, "anggota_required")
		return
	}
	if in.HubunganKeluarga == domain.SHDKKepala {
		httpx.Err(w, r, 422, "head_via_update")
		return
	}
	tx, err := h.DB.Begin(r.Context())
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	defer tx.Rollback(r.Context())
	var wid int
	if err = tx.QueryRow(r.Context(), "SELECT wilayah_id FROM keluarga WHERE id=$1 FOR UPDATE", kid).Scan(&wid); err != nil {
		httpx.Err(w, r, 404, "keluarga_not_found")
		return
	}
	var sudah *int64
	var status string
	if err = tx.QueryRow(r.Context(), "SELECT keluarga_id, status_dasar::text FROM penduduk WHERE id=$1 FOR UPDATE", in.PendudukID).Scan(&sudah, &status); err != nil || status != "hidup" {
		httpx.Err(w, r, 422, "penduduk_not_alive")
		return
	}
	if sudah != nil {
		httpx.Err(w, r, 409, "penduduk_in_keluarga")
		return
	}
	if _, err = tx.Exec(r.Context(), "UPDATE penduduk SET keluarga_id=$1, hubungan_keluarga=$2, wilayah_id=$3, updated_at=now() WHERE id=$4",
		kid, in.HubunganKeluarga, wid, in.PendudukID); err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	if err = h.logKeluarga(r, tx, kid, domain.PKAnggotaMasuk, &in.PendudukID, map[string]any{"hubungan": in.HubunganKeluarga}); err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	if err = tx.Commit(r.Context()); err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// AnggotaUpdate mengubah hubungan; menetapkan "kepala" menukar kepala lama menjadi "lainnya".
func (h *Handler) AnggotaUpdate(w http.ResponseWriter, r *http.Request) {
	kid, ok1 := app.IDParam(r, "id")
	pid, ok2 := app.IDParam(r, "pid")
	var in anggotaIn
	if !ok1 || !ok2 || httpx.Decode(r, &in) != nil || !validSHDK(in.HubunganKeluarga) {
		httpx.Err(w, r, 422, "shdk_invalid")
		return
	}
	tx, err := h.DB.Begin(r.Context())
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	defer tx.Rollback(r.Context())
	kels, err := lockKK(r.Context(), tx, kid)
	if err != nil {
		writeErr(w, r, err)
		return
	}
	k := kels[kid]
	var cur int
	var hidup bool
	if err = tx.QueryRow(r.Context(), "SELECT coalesce(hubungan_keluarga,0), status_dasar::text='hidup' FROM penduduk WHERE id=$1 AND keluarga_id=$2 FOR UPDATE", pid, kid).Scan(&cur, &hidup); err != nil {
		httpx.Err(w, r, 404, "anggota_not_found")
		return
	}
	isKepala := cur == domain.SHDKKepala
	switch {
	case in.HubunganKeluarga == domain.SHDKKepala && !isKepala:
		if !hidup {
			httpx.Err(w, r, 422, "penduduk_not_alive")
			return
		}
		err = h.gantiKepala(r.Context(), tx, r, k, pid, domain.SHDKLainnya)
	case isKepala && in.HubunganKeluarga != domain.SHDKKepala:
		httpx.Err(w, r, 422, "pick_other_head")
		return
	default:
		_, err = tx.Exec(r.Context(), "UPDATE penduduk SET hubungan_keluarga=$1, updated_at=now() WHERE id=$2", in.HubunganKeluarga, pid)
		if err == nil && cur != in.HubunganKeluarga {
			err = h.logKeluarga(r, tx, kid, domain.PKHubunganUbah, &pid, map[string]any{"dari": cur, "ke": in.HubunganKeluarga})
		}
	}
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	if err = tx.Commit(r.Context()); err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) AnggotaRemove(w http.ResponseWriter, r *http.Request) {
	kid, ok1 := app.IDParam(r, "id")
	pid, ok2 := app.IDParam(r, "pid")
	if !ok1 || !ok2 {
		httpx.Err(w, r, 400, "invalid_id")
		return
	}
	tx, err := h.DB.Begin(r.Context())
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	defer tx.Rollback(r.Context())
	var kepala *int64
	if err = tx.QueryRow(r.Context(), "SELECT kepala_penduduk_id FROM keluarga WHERE id=$1 FOR UPDATE", kid).Scan(&kepala); err != nil {
		httpx.Err(w, r, 404, "keluarga_not_found")
		return
	}
	if kepala != nil && *kepala == pid {
		httpx.Err(w, r, 422, "head_cannot_leave")
		return
	}
	tag, err := tx.Exec(r.Context(), "UPDATE penduduk SET keluarga_id=NULL, hubungan_keluarga=NULL, updated_at=now() WHERE id=$1 AND keluarga_id=$2", pid, kid)
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	if tag.RowsAffected() == 0 {
		httpx.Err(w, r, 404, "anggota_not_found")
		return
	}
	if err = h.logKeluarga(r, tx, kid, domain.PKAnggotaKeluar, &pid, nil); err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	if err = tx.Commit(r.Context()); err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
