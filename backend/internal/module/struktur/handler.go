package struktur

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/erakependudukan/backend/internal/app"
	"github.com/erakependudukan/backend/internal/httpx"
	"github.com/jackc/pgx/v5"
)

func itoa(n int64) string { return strconv.FormatInt(n, 10) }

func bad(w http.ResponseWriter, r *http.Request, field string) {
	httpx.ErrP(w, r, 422, "validation_failed", map[string]string{"field": field})
}

func teks(s string, min, max int) (string, bool) {
	s = strings.Join(strings.Fields(s), " ")
	n := utf8.RuneCountInString(s)
	return s, n >= min && n <= max
}

// tanggal membaca YYYY-MM-DD; kosong = zero value (ok true).
func tanggal(s string) (time.Time, bool) {
	if s == "" {
		return time.Time{}, true
	}
	t, err := time.Parse("2006-01-02", s)
	return t, err == nil
}

// Pohon: seluruh unit (datar, klien yang menyusun pohon) beserta anggota yang masih menjabat.
// ?riwayat=1 menyertakan anggota yang sudah berhenti.
func (h *Handler) Pohon(w http.ResponseWriter, r *http.Request) {
	riwayat := r.URL.Query().Get("riwayat") == "1"
	ctx := r.Context()
	urows, err := h.DB.Query(ctx, `SELECT id, coalesce(parent_id,0), nama, jenis, coalesce(keterangan,''), urut, aktif FROM struktur_unit ORDER BY urut, nama, id`)
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	defer urows.Close()
	units := []map[string]any{}
	for urows.Next() {
		var id, parent int64
		var nama, jenis, ket string
		var urut int
		var aktif bool
		if urows.Scan(&id, &parent, &nama, &jenis, &ket, &urut, &aktif) != nil {
			httpx.Err(w, r, 500, "internal_error")
			return
		}
		units = append(units, map[string]any{"id": id, "parent_id": parent, "nama": nama, "jenis": jenis, "keterangan": ket, "urut": urut, "aktif": aktif})
	}
	urows.Close()

	arows, err := h.DB.Query(ctx, `SELECT id, unit_id, coalesce(penduduk_id,0), nama, jabatan, urut, mulai::text, coalesce(selesai::text,''),
		       coalesce(penduduk_id IS NOT NULL AND EXISTS (SELECT 1 FROM penduduk_foto f WHERE f.penduduk_id = struktur_anggota.penduduk_id), false),
		       coalesce((SELECT jenis_kelamin::text FROM penduduk p WHERE p.id = struktur_anggota.penduduk_id), '')
		FROM struktur_anggota WHERE $1 OR selesai IS NULL ORDER BY urut, nama, id`, riwayat)
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	defer arows.Close()
	anggota := []map[string]any{}
	for arows.Next() {
		var id, unit, pid int64
		var nama, jabatan, mulai, selesai, jk string
		var urut int
		var foto bool
		if arows.Scan(&id, &unit, &pid, &nama, &jabatan, &urut, &mulai, &selesai, &foto, &jk) != nil {
			httpx.Err(w, r, 500, "internal_error")
			return
		}
		anggota = append(anggota, map[string]any{"id": id, "unit_id": unit, "penduduk_id": pid, "nama": nama, "jabatan": jabatan, "urut": urut, "mulai": mulai, "selesai": selesai, "ada_foto": foto, "jk": jk})
	}
	httpx.JSON(w, 200, map[string]any{"unit": units, "anggota": anggota})
}

type unitIn struct {
	ParentID   int64  `json:"parent_id"`
	Nama       string `json:"nama"`
	Jenis      string `json:"jenis"`
	Keterangan string `json:"keterangan"`
	Urut       int    `json:"urut"`
	Aktif      *bool  `json:"aktif"`
}

func (in *unitIn) valid() (string, bool) {
	var ok bool
	if in.Nama, ok = teks(in.Nama, 1, 100); !ok {
		return "nama", false
	}
	if strings.TrimSpace(in.Jenis) == "" {
		in.Jenis = "Seksi"
	}
	if in.Jenis, ok = teks(in.Jenis, 1, 40); !ok {
		return "jenis", false
	}
	in.Keterangan = strings.TrimSpace(in.Keterangan)
	if utf8.RuneCountInString(in.Keterangan) > 500 {
		return "keterangan", false
	}
	if in.Urut < 0 || in.Urut > 100000 {
		return "urut", false
	}
	return "", true
}

func ada(ctx context.Context, tx pgx.Tx, tabel string, id int64) (bool, error) {
	var n int
	err := tx.QueryRow(ctx, "SELECT count(*) FROM "+tabel+" WHERE id=$1", id).Scan(&n)
	return n > 0, err
}

func (h *Handler) TambahUnit(w http.ResponseWriter, r *http.Request) {
	var in unitIn
	if httpx.Decode(r, &in) != nil {
		httpx.Err(w, r, 400, "bad_request")
		return
	}
	if f, ok := in.valid(); !ok {
		bad(w, r, f)
		return
	}
	tx, err := h.DB.Begin(r.Context())
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	defer tx.Rollback(r.Context())
	if in.ParentID > 0 {
		if ok, err := ada(r.Context(), tx, "struktur_unit", in.ParentID); err != nil {
			httpx.Err(w, r, 500, "internal_error")
			return
		} else if !ok {
			httpx.Err(w, r, 404, "struktur_unit_not_found")
			return
		}
	}
	var id int64
	err = tx.QueryRow(r.Context(), `INSERT INTO struktur_unit(parent_id,nama,jenis,keterangan,urut) VALUES(nullif($1,0),$2,$3,nullif($4,''),$5) RETURNING id`,
		in.ParentID, in.Nama, in.Jenis, in.Keterangan, in.Urut).Scan(&id)
	if err == nil {
		err = app.Audit(r.Context(), tx, "create", "struktur_unit", itoa(id), map[string]any{"nama": in.Nama, "jenis": in.Jenis, "parent_id": in.ParentID})
	}
	if err == nil {
		err = tx.Commit(r.Context())
	}
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	httpx.JSON(w, 201, map[string]any{"id": id})
}

// UbahUnit: nama, jenis, urutan, status aktif, dan pindah induk (mengubah susunan kapan saja).
func (h *Handler) UbahUnit(w http.ResponseWriter, r *http.Request) {
	id, ok := app.IDParam(r, "id")
	if !ok {
		httpx.Err(w, r, 400, "invalid_id")
		return
	}
	var in unitIn
	if httpx.Decode(r, &in) != nil {
		httpx.Err(w, r, 400, "bad_request")
		return
	}
	if f, ok := in.valid(); !ok {
		bad(w, r, f)
		return
	}
	if in.Aktif == nil {
		bad(w, r, "aktif")
		return
	}
	tx, err := h.DB.Begin(r.Context())
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	defer tx.Rollback(r.Context())
	if ok, err := ada(r.Context(), tx, "struktur_unit", id); err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	} else if !ok {
		httpx.Err(w, r, 404, "struktur_unit_not_found")
		return
	}
	if in.ParentID > 0 {
		// Induk baru tidak boleh unit itu sendiri atau keturunannya (akan membentuk lingkaran).
		var lingkaran bool
		if err = tx.QueryRow(r.Context(), `WITH RECURSIVE turunan AS (
				SELECT id FROM struktur_unit WHERE id=$1
				UNION ALL SELECT u.id FROM struktur_unit u JOIN turunan t ON u.parent_id=t.id)
			SELECT EXISTS (SELECT 1 FROM turunan WHERE id=$2)`, id, in.ParentID).Scan(&lingkaran); err != nil {
			httpx.Err(w, r, 500, "internal_error")
			return
		}
		if lingkaran {
			httpx.Err(w, r, 409, "struktur_cycle")
			return
		}
		if ok, err := ada(r.Context(), tx, "struktur_unit", in.ParentID); err != nil {
			httpx.Err(w, r, 500, "internal_error")
			return
		} else if !ok {
			httpx.Err(w, r, 404, "struktur_unit_not_found")
			return
		}
	}
	if _, err = tx.Exec(r.Context(), `UPDATE struktur_unit SET parent_id=nullif($2,0), nama=$3, jenis=$4, keterangan=nullif($5,''), urut=$6, aktif=$7 WHERE id=$1`,
		id, in.ParentID, in.Nama, in.Jenis, in.Keterangan, in.Urut, *in.Aktif); err == nil {
		err = app.Audit(r.Context(), tx, "update", "struktur_unit", itoa(id), map[string]any{"nama": in.Nama, "jenis": in.Jenis, "parent_id": in.ParentID, "aktif": *in.Aktif})
	}
	if err == nil {
		err = tx.Commit(r.Context())
	}
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// HapusUnit: hanya unit yang kosong (tanpa sub-unit dan tanpa riwayat anggota); selain itu cukup dinonaktifkan.
func (h *Handler) HapusUnit(w http.ResponseWriter, r *http.Request) {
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
	var anak, anggota int
	if err = tx.QueryRow(r.Context(), `SELECT (SELECT count(*) FROM struktur_unit WHERE parent_id=$1), (SELECT count(*) FROM struktur_anggota WHERE unit_id=$1)`, id).Scan(&anak, &anggota); err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	if anak > 0 || anggota > 0 {
		httpx.Err(w, r, 409, "struktur_unit_not_empty")
		return
	}
	tag, err := tx.Exec(r.Context(), "DELETE FROM struktur_unit WHERE id=$1", id)
	if err == nil && tag.RowsAffected() == 0 {
		httpx.Err(w, r, 404, "struktur_unit_not_found")
		return
	}
	if err == nil {
		err = app.Audit(r.Context(), tx, "delete", "struktur_unit", itoa(id), map[string]any{})
	}
	if err == nil {
		err = tx.Commit(r.Context())
	}
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

type anggotaIn struct {
	UnitID     int64  `json:"unit_id"`
	PendudukID int64  `json:"penduduk_id"`
	Nama       string `json:"nama"`
	Jabatan    string `json:"jabatan"`
	Urut       int    `json:"urut"`
	Mulai      string `json:"mulai"`
}

// valid memeriksa isian; nama diisi dari data penduduk bila ditautkan dan nama tidak diketik.
// Mengembalikan (field, "") untuk isian salah atau ("", kode) untuk galat lain; keduanya kosong bila sah.
func valid(ctx context.Context, tx pgx.Tx, in *anggotaIn) (field, code string) {
	if strings.TrimSpace(in.Jabatan) == "" {
		in.Jabatan = "Anggota"
	}
	var ok bool
	if in.Jabatan, ok = teks(in.Jabatan, 1, 60); !ok {
		return "jabatan", ""
	}
	if in.Urut < 0 || in.Urut > 100000 {
		return "urut", ""
	}
	if _, ok = tanggal(in.Mulai); !ok {
		return "mulai", ""
	}
	if in.PendudukID > 0 {
		var nama string
		if err := tx.QueryRow(ctx, "SELECT nama FROM penduduk WHERE id=$1", in.PendudukID).Scan(&nama); err == pgx.ErrNoRows {
			return "", "penduduk_not_found"
		} else if err != nil {
			return "", "internal_error"
		}
		if strings.TrimSpace(in.Nama) == "" {
			in.Nama = nama
		}
	}
	if in.Nama, ok = teks(in.Nama, 1, 100); !ok {
		return "nama", ""
	}
	if ok, err := ada(ctx, tx, "struktur_unit", in.UnitID); err != nil {
		return "", "internal_error"
	} else if !ok {
		return "", "struktur_unit_not_found"
	}
	return "", ""
}

func gagal(w http.ResponseWriter, r *http.Request, field, code string) bool {
	switch {
	case field != "":
		bad(w, r, field)
	case code == "internal_error":
		httpx.Err(w, r, 500, code)
	case code != "":
		httpx.Err(w, r, 404, code)
	default:
		return false
	}
	return true
}

func (h *Handler) TambahAnggota(w http.ResponseWriter, r *http.Request) {
	var in anggotaIn
	if httpx.Decode(r, &in) != nil {
		httpx.Err(w, r, 400, "bad_request")
		return
	}
	tx, err := h.DB.Begin(r.Context())
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	defer tx.Rollback(r.Context())
	if f, c := valid(r.Context(), tx, &in); gagal(w, r, f, c) {
		return
	}
	var id int64
	err = tx.QueryRow(r.Context(), `INSERT INTO struktur_anggota(unit_id,penduduk_id,nama,jabatan,urut,mulai) VALUES($1,nullif($2,0),$3,$4,$5,coalesce(nullif($6,'')::date,current_date)) RETURNING id`,
		in.UnitID, in.PendudukID, in.Nama, in.Jabatan, in.Urut, in.Mulai).Scan(&id)
	if err == nil {
		err = app.Audit(r.Context(), tx, "create", "struktur_anggota", itoa(id), map[string]any{"unit_id": in.UnitID, "nama": in.Nama, "jabatan": in.Jabatan})
	}
	if err == nil {
		err = tx.Commit(r.Context())
	}
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	httpx.JSON(w, 201, map[string]any{"id": id})
}

// UbahAnggota: jabatan, urutan, nama, atau pindah ke unit lain.
func (h *Handler) UbahAnggota(w http.ResponseWriter, r *http.Request) {
	id, ok := app.IDParam(r, "id")
	if !ok {
		httpx.Err(w, r, 400, "invalid_id")
		return
	}
	var in anggotaIn
	if httpx.Decode(r, &in) != nil {
		httpx.Err(w, r, 400, "bad_request")
		return
	}
	tx, err := h.DB.Begin(r.Context())
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	defer tx.Rollback(r.Context())
	if f, c := valid(r.Context(), tx, &in); gagal(w, r, f, c) {
		return
	}
	tag, err := tx.Exec(r.Context(), `UPDATE struktur_anggota SET unit_id=$2, penduduk_id=nullif($3,0), nama=$4, jabatan=$5, urut=$6 WHERE id=$1`,
		id, in.UnitID, in.PendudukID, in.Nama, in.Jabatan, in.Urut)
	if err == nil && tag.RowsAffected() == 0 {
		httpx.Err(w, r, 404, "struktur_anggota_not_found")
		return
	}
	if err == nil {
		err = app.Audit(r.Context(), tx, "update", "struktur_anggota", itoa(id), map[string]any{"unit_id": in.UnitID, "nama": in.Nama, "jabatan": in.Jabatan})
	}
	if err == nil {
		err = tx.Commit(r.Context())
	}
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// Berhenti: akhiri keanggotaan (tanggal selesai) tanpa menghapus riwayat. Body opsional {"selesai":"YYYY-MM-DD"}.
func (h *Handler) Berhenti(w http.ResponseWriter, r *http.Request) {
	id, ok := app.IDParam(r, "id")
	if !ok {
		httpx.Err(w, r, 400, "invalid_id")
		return
	}
	var in struct {
		Selesai string `json:"selesai"`
	}
	_ = httpx.Decode(r, &in)
	akhir, ok := tanggal(in.Selesai)
	if !ok {
		bad(w, r, "selesai")
		return
	}
	tx, err := h.DB.Begin(r.Context())
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	defer tx.Rollback(r.Context())
	var mulai time.Time
	var selesai *time.Time
	if err = tx.QueryRow(r.Context(), "SELECT mulai, selesai FROM struktur_anggota WHERE id=$1 FOR UPDATE", id).Scan(&mulai, &selesai); err == pgx.ErrNoRows {
		httpx.Err(w, r, 404, "struktur_anggota_not_found")
		return
	} else if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	if selesai != nil {
		httpx.Err(w, r, 409, "struktur_already_ended")
		return
	}
	if !akhir.IsZero() && akhir.Before(mulai) {
		bad(w, r, "selesai")
		return
	}
	if _, err = tx.Exec(r.Context(), "UPDATE struktur_anggota SET selesai=coalesce(nullif($2,'')::date, current_date) WHERE id=$1", id, in.Selesai); err == nil {
		err = app.Audit(r.Context(), tx, "berhenti", "struktur_anggota", itoa(id), map[string]any{"selesai": in.Selesai})
	}
	if err == nil {
		err = tx.Commit(r.Context())
	}
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// HapusAnggota: koreksi salah input (hapus permanen). Untuk pergantian pengurus gunakan Berhenti.
func (h *Handler) HapusAnggota(w http.ResponseWriter, r *http.Request) {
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
	tag, err := tx.Exec(r.Context(), "DELETE FROM struktur_anggota WHERE id=$1", id)
	if err == nil && tag.RowsAffected() == 0 {
		httpx.Err(w, r, 404, "struktur_anggota_not_found")
		return
	}
	if err == nil {
		err = app.Audit(r.Context(), tx, "delete", "struktur_anggota", itoa(id), map[string]any{})
	}
	if err == nil {
		err = tx.Commit(r.Context())
	}
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
