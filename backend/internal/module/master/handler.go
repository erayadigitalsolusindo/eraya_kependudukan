package master

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/erakependudukan/backend/internal/app"
	"github.com/erakependudukan/backend/internal/auth"
	"github.com/erakependudukan/backend/internal/domain"
	"github.com/erakependudukan/backend/internal/httpx"
	"github.com/erakependudukan/backend/internal/tenant"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
)

func bad(w http.ResponseWriter, r *http.Request, field string) {
	httpx.ErrP(w, r, 422, "validation_failed", map[string]string{"field": field})
}

func teks(s string, min, max int) (string, bool) {
	s = strings.Join(strings.Fields(s), " ")
	n := utf8.RuneCountInString(s)
	return s, n >= min && n <= max
}

// List: seluruh master data (termasuk nonaktif, agar label data lama tetap terbaca).
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	if domain.Refs() == nil {
		if err := Load(r.Context(), h.DB); err != nil {
			httpx.Err(w, r, 500, "internal_error")
			return
		}
	}
	out := map[string][]domain.RefItem{}
	for _, g := range domain.MasterGroups {
		if l, ok := domain.Refs()[g]; ok {
			out[g] = l
		}
	}
	httpx.JSON(w, 200, out)
}

// tambah menyisipkan pilihan baru dengan kode berikutnya pada kelompok.
func tambah(ctx context.Context, tx pgx.Tx, group, namaID, namaEN string) (int, error) {
	var kode int
	if err := tx.QueryRow(ctx, "SELECT coalesce(max(kode), 0) + 1 FROM master_data WHERE kelompok=$1", group).Scan(&kode); err != nil {
		return 0, err
	}
	if kode > 32000 {
		return 0, errPenuh
	}
	_, err := tx.Exec(ctx, "INSERT INTO master_data(kelompok, kode, nama_id, nama_en, urut) VALUES($1,$2::int,$3,$4,$2::int)", group, kode, namaID, namaEN)
	return kode, err
}

type penuh string

func (e penuh) Error() string { return string(e) }

const errPenuh = penuh("master_full")

// duplikat: nama (id atau en) sudah ada pada kelompok.
func duplikat(ctx context.Context, tx pgx.Tx, group, namaID, namaEN string) (bool, error) {
	var n int
	err := tx.QueryRow(ctx, "SELECT count(*) FROM master_data WHERE kelompok=$1 AND (lower(nama_id)=lower($2) OR lower(nama_en)=lower($3))", group, namaID, namaEN).Scan(&n)
	return n > 0, err
}

type input struct {
	NamaID string `json:"nama_id"`
	NamaEN string `json:"nama_en"`
}

func (in *input) valid() (field string, ok bool) {
	var ok1, ok2 bool
	if in.NamaID, ok1 = teks(in.NamaID, 1, 120); !ok1 {
		return "nama_id", false
	}
	if strings.TrimSpace(in.NamaEN) == "" {
		in.NamaEN = in.NamaID
	}
	if in.NamaEN, ok2 = teks(in.NamaEN, 1, 120); !ok2 {
		return "nama_en", false
	}
	return "", true
}

// Tambah: pilihan baru pada kelompok (Administrator platform).
func (h *Handler) Tambah(w http.ResponseWriter, r *http.Request) {
	group := chi.URLParam(r, "kelompok")
	if !domain.IsMasterGroup(group) {
		httpx.Err(w, r, 404, "master_not_found")
		return
	}
	var in input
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
	if dup, err := duplikat(r.Context(), tx, group, in.NamaID, in.NamaEN); err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	} else if dup {
		httpx.Err(w, r, 409, "master_duplicate")
		return
	}
	kode, err := tambah(r.Context(), tx, group, in.NamaID, in.NamaEN)
	if err == nil {
		err = app.Audit(r.Context(), tx, "create", "master", group+"/"+strconv.Itoa(kode), map[string]any{"nama_id": in.NamaID, "nama_en": in.NamaEN})
	}
	if err == nil {
		err = tx.Commit(r.Context())
	}
	if app.IsUnique(err) {
		httpx.Err(w, r, 409, "master_duplicate")
		return
	}
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	_ = Load(r.Context(), h.DB)
	httpx.JSON(w, 201, map[string]any{"kode": kode})
}

// Ubah: nama, status aktif, dan urutan pilihan. Kode tidak pernah berubah.
func (h *Handler) Ubah(w http.ResponseWriter, r *http.Request) {
	group := chi.URLParam(r, "kelompok")
	kode, err := strconv.Atoi(chi.URLParam(r, "kode"))
	if err != nil || !domain.IsMasterGroup(group) {
		httpx.Err(w, r, 404, "master_not_found")
		return
	}
	var in struct {
		input
		Aktif *bool `json:"aktif"`
		Urut  *int  `json:"urut"`
	}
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
	urut := kode
	if in.Urut != nil {
		urut = *in.Urut
		if urut < 0 || urut > 100000 {
			bad(w, r, "urut")
			return
		}
	}
	tx, err := h.DB.Begin(r.Context())
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	defer tx.Rollback(r.Context())
	var n int
	if err = tx.QueryRow(r.Context(), "SELECT count(*) FROM master_data WHERE kelompok=$1 AND kode<>$2 AND (lower(nama_id)=lower($3) OR lower(nama_en)=lower($4))",
		group, kode, in.NamaID, in.NamaEN).Scan(&n); err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	if n > 0 {
		httpx.Err(w, r, 409, "master_duplicate")
		return
	}
	tag, err := tx.Exec(r.Context(), "UPDATE master_data SET nama_id=$3, nama_en=$4, aktif=$5, urut=$6 WHERE kelompok=$1 AND kode=$2", group, kode, in.NamaID, in.NamaEN, *in.Aktif, urut)
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	if tag.RowsAffected() == 0 {
		httpx.Err(w, r, 404, "master_not_found")
		return
	}
	if err = app.Audit(r.Context(), tx, "update", "master", group+"/"+strconv.Itoa(kode), map[string]any{"nama_id": in.NamaID, "nama_en": in.NamaEN, "aktif": *in.Aktif, "urut": urut}); err == nil {
		err = tx.Commit(r.Context())
	}
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	_ = Load(r.Context(), h.DB)
	w.WriteHeader(http.StatusNoContent)
}

// Ajukan: Administrator desa meminta penambahan pilihan kepada Administrator platform.
func (h *Handler) Ajukan(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Kelompok string `json:"kelompok"`
		Nama     string `json:"nama"`
		Catatan  string `json:"catatan"`
	}
	if httpx.Decode(r, &in) != nil {
		httpx.Err(w, r, 400, "bad_request")
		return
	}
	if !domain.IsMasterGroup(in.Kelompok) {
		bad(w, r, "kelompok")
		return
	}
	nama, ok := teks(in.Nama, 2, 120)
	if !ok {
		bad(w, r, "nama")
		return
	}
	catatan, ok := teks(in.Catatan, 0, 500)
	if !ok {
		bad(w, r, "catatan")
		return
	}
	var id int64
	if err := h.DB.QueryRow(r.Context(), `INSERT INTO master_permohonan(desa_id, kelompok, nama, catatan, diajukan_oleh) VALUES($1,$2,$3,NULLIF($4,''),$5) RETURNING id`,
		tenant.From(r.Context()), in.Kelompok, nama, catatan, auth.From(r.Context()).UserID).Scan(&id); err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	httpx.JSON(w, 201, map[string]any{"id": id})
}

// Permohonan: Administrator platform melihat semua; pengguna desa hanya milik desanya.
func (h *Handler) Permohonan(w http.ResponseWriter, r *http.Request) {
	status := r.URL.Query().Get("status")
	if status != "selesai" && status != "ditolak" {
		status = "menunggu"
	}
	desa := auth.From(r.Context()).DesaID // 0 = Administrator platform
	rows, err := h.DB.Query(r.Context(), `SELECT m.id, m.desa_id, d.nama_desa, m.kelompok, m.nama, coalesce(m.catatan,''), m.status, coalesce(m.alasan,''),
			coalesce(m.kode,0), coalesce(u.username,''), m.created_at::date::text
		FROM master_permohonan m JOIN desa d ON d.id=m.desa_id LEFT JOIN users u ON u.id=m.diajukan_oleh
		WHERE m.status=$1 AND ($2=0 OR m.desa_id=$2) ORDER BY m.id DESC LIMIT 500`, status, desa)
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var id int64
		var desaID, kode int
		var namaDesa, kel, nama, catatan, st, alasan, oleh, tgl string
		if rows.Scan(&id, &desaID, &namaDesa, &kel, &nama, &catatan, &st, &alasan, &kode, &oleh, &tgl) != nil {
			httpx.Err(w, r, 500, "internal_error")
			return
		}
		out = append(out, map[string]any{"id": id, "desa_id": desaID, "desa": namaDesa, "kelompok": kel, "nama": nama, "catatan": catatan,
			"status": st, "alasan": alasan, "kode": kode, "pengaju": oleh, "tanggal": tgl})
	}
	httpx.JSON(w, 200, out)
}

// Selesai: permohonan dikabulkan. Bila nama_id diisi, pilihan baru langsung ditambahkan ke master data.
func (h *Handler) Selesai(w http.ResponseWriter, r *http.Request) {
	id, ok := app.IDParam(r, "id")
	if !ok {
		httpx.Err(w, r, 400, "invalid_id")
		return
	}
	var in input
	_ = httpx.Decode(r, &in)
	buat := strings.TrimSpace(in.NamaID) != ""
	if buat {
		if f, ok := in.valid(); !ok {
			bad(w, r, f)
			return
		}
	}
	tx, err := h.DB.Begin(r.Context())
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	defer tx.Rollback(r.Context())
	var status, group string
	if err = tx.QueryRow(r.Context(), "SELECT status, kelompok FROM master_permohonan WHERE id=$1 FOR UPDATE", id).Scan(&status, &group); err == pgx.ErrNoRows {
		httpx.Err(w, r, 404, "permohonan_not_found")
		return
	} else if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	if status != "menunggu" {
		httpx.Err(w, r, 409, "permohonan_decided")
		return
	}
	var kode *int
	if buat {
		if dup, err := duplikat(r.Context(), tx, group, in.NamaID, in.NamaEN); err != nil {
			httpx.Err(w, r, 500, "internal_error")
			return
		} else if dup {
			httpx.Err(w, r, 409, "master_duplicate")
			return
		}
		k, err := tambah(r.Context(), tx, group, in.NamaID, in.NamaEN)
		if err != nil {
			httpx.Err(w, r, 500, "internal_error")
			return
		}
		kode = &k
	}
	if _, err = tx.Exec(r.Context(), "UPDATE master_permohonan SET status='selesai', kode=$2, diputuskan_oleh=$3, diputuskan_at=now() WHERE id=$1", id, kode, auth.From(r.Context()).UserID); err == nil {
		err = app.Audit(r.Context(), tx, "setujui", "master_permohonan", strconv.FormatInt(id, 10), map[string]any{"kelompok": group, "kode": kode})
	}
	if err == nil {
		err = tx.Commit(r.Context())
	}
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	_ = Load(r.Context(), h.DB)
	httpx.JSON(w, 200, map[string]any{"kode": kode})
}

// Tolak: permohonan tidak dikabulkan, disertai alasan.
func (h *Handler) Tolak(w http.ResponseWriter, r *http.Request) {
	id, ok := app.IDParam(r, "id")
	if !ok {
		httpx.Err(w, r, 400, "invalid_id")
		return
	}
	var in struct {
		Alasan string `json:"alasan"`
	}
	_ = httpx.Decode(r, &in)
	alasan, ok := teks(in.Alasan, 0, 300)
	if !ok {
		bad(w, r, "alasan")
		return
	}
	tag, err := h.DB.Exec(r.Context(), "UPDATE master_permohonan SET status='ditolak', alasan=NULLIF($2,''), diputuskan_oleh=$3, diputuskan_at=now() WHERE id=$1 AND status='menunggu'",
		id, alasan, auth.From(r.Context()).UserID)
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	if tag.RowsAffected() == 0 {
		httpx.Err(w, r, 409, "permohonan_decided")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
