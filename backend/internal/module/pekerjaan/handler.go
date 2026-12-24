package pekerjaan

import (
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/erakependudukan/backend/internal/app"
	"github.com/erakependudukan/backend/internal/auth"
	"github.com/erakependudukan/backend/internal/httpx"
	"github.com/jackc/pgx/v5"
)

// kodeLainnya = kode baku pekerjaan "Lainnya" (lihat domain.Referensi).
const kodeLainnya = 29

func itoa(n int64) string { return strconv.FormatInt(n, 10) }

// Disetujui: pekerjaan tambahan desa yang sudah disetujui (kode >= 100).
func (h *Handler) Disetujui(w http.ResponseWriter, r *http.Request) {
	rows, err := h.DB.Query(r.Context(), "SELECT kode, nama FROM pekerjaan_kustom WHERE status='disetujui' ORDER BY nama")
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var kode int
		var nama string
		if rows.Scan(&kode, &nama) != nil {
			httpx.Err(w, r, 500, "internal_error")
			return
		}
		out = append(out, map[string]any{"kode": kode, "nama": nama})
	}
	httpx.JSON(w, 200, out)
}

// Usulan: antrean usulan (default menunggu) beserta jumlah penduduk yang memakainya.
func (h *Handler) Usulan(w http.ResponseWriter, r *http.Request) {
	status := r.URL.Query().Get("status")
	if status != "disetujui" && status != "ditolak" {
		status = "menunggu"
	}
	rows, err := h.DB.Query(r.Context(), `SELECT k.id, k.nama, k.status, coalesce(k.kode,0), coalesce(k.alasan,''), k.created_at::date::text,
			coalesce(u.username,''),
			CASE WHEN k.status='disetujui'
				THEN (SELECT count(*) FROM penduduk p WHERE p.pekerjaan=k.kode)
				ELSE (SELECT count(*) FROM penduduk p JOIN penduduk_detail d ON d.penduduk_id=p.id
					WHERE p.pekerjaan=$2 AND lower(d.pekerjaan_lain)=lower(k.nama)) END
		FROM pekerjaan_kustom k LEFT JOIN users u ON u.id=k.diajukan_oleh
		WHERE k.status=$1 ORDER BY k.id DESC LIMIT 500`, status, kodeLainnya)
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var id, jumlah int64
		var nama, st, alasan, tgl, oleh string
		var kode int
		if rows.Scan(&id, &nama, &st, &kode, &alasan, &tgl, &oleh, &jumlah) != nil {
			httpx.Err(w, r, 500, "internal_error")
			return
		}
		out = append(out, map[string]any{"id": id, "nama": nama, "status": st, "kode": kode, "alasan": alasan, "tanggal": tgl, "pengaju": oleh, "jumlah": jumlah})
	}
	httpx.JSON(w, 200, out)
}

// Setujui: beri kode baru, lalu pindahkan penduduk ber-"Lainnya" dengan teks yang sama ke kode itu.
// Body opsional {"nama": "..."} untuk merapikan penulisan sebelum disetujui.
func (h *Handler) Setujui(w http.ResponseWriter, r *http.Request) {
	id, ok := app.IDParam(r, "id")
	if !ok {
		httpx.Err(w, r, 400, "invalid_id")
		return
	}
	var in struct {
		Nama string `json:"nama"`
	}
	_ = httpx.Decode(r, &in)
	nama := strings.TrimSpace(in.Nama)
	if n := utf8.RuneCountInString(nama); nama != "" && (n < 2 || n > 100) {
		httpx.ErrP(w, r, 422, "validation_failed", map[string]string{"field": "nama"})
		return
	}
	tx, err := h.DB.Begin(r.Context())
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	defer tx.Rollback(r.Context())

	var lama, status string
	if err = tx.QueryRow(r.Context(), "SELECT nama, status FROM pekerjaan_kustom WHERE id=$1 FOR UPDATE", id).Scan(&lama, &status); err == pgx.ErrNoRows {
		httpx.Err(w, r, 404, "usulan_not_found")
		return
	} else if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	if status != "menunggu" {
		httpx.Err(w, r, 409, "usulan_decided")
		return
	}
	if nama == "" {
		nama = lama
	}
	var kode int
	if err = tx.QueryRow(r.Context(), "SELECT greatest(coalesce(max(kode), 99), 99) + 1 FROM pekerjaan_kustom").Scan(&kode); err != nil || kode > 32000 {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	if _, err = tx.Exec(r.Context(), `UPDATE pekerjaan_kustom SET nama=$2, status='disetujui', kode=$3, diputuskan_oleh=$4, diputuskan_at=now() WHERE id=$1`,
		id, nama, kode, auth.From(r.Context()).UserID); err != nil {
		if app.IsUnique(err) {
			httpx.Err(w, r, 409, "usulan_decided") // nama sudah dipakai usulan lain
			return
		}
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	// Pindahkan penduduk yang memakai teks lama maupun teks yang sudah dirapikan.
	var n int64
	if err = tx.QueryRow(r.Context(), `WITH t AS (
			SELECT d.penduduk_id FROM penduduk_detail d JOIN penduduk p ON p.id=d.penduduk_id
			WHERE p.pekerjaan=$1 AND lower(d.pekerjaan_lain) IN (lower($2), lower($3))),
		u AS (UPDATE penduduk SET pekerjaan=$4, updated_at=now() WHERE id IN (SELECT penduduk_id FROM t) RETURNING id),
		c AS (UPDATE penduduk_detail SET pekerjaan_lain=NULL WHERE penduduk_id IN (SELECT id FROM u) RETURNING 1)
		SELECT count(*) FROM u`, kodeLainnya, lama, nama, kode).Scan(&n); err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	if err = app.Audit(r.Context(), tx, "setujui", "pekerjaan", itoa(id), map[string]any{"nama": nama, "kode": kode, "penduduk": n}); err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	if err = tx.Commit(r.Context()); err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	httpx.JSON(w, 200, map[string]any{"kode": kode, "penduduk": n})
}

// Tolak: penduduk terkait tetap tercatat "Lainnya" dengan keterangannya.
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
	alasan := strings.TrimSpace(in.Alasan)
	if utf8.RuneCountInString(alasan) > 300 {
		httpx.ErrP(w, r, 422, "validation_failed", map[string]string{"field": "alasan"})
		return
	}
	tx, err := h.DB.Begin(r.Context())
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	defer tx.Rollback(r.Context())
	var status string
	if err = tx.QueryRow(r.Context(), "SELECT status FROM pekerjaan_kustom WHERE id=$1 FOR UPDATE", id).Scan(&status); err == pgx.ErrNoRows {
		httpx.Err(w, r, 404, "usulan_not_found")
		return
	} else if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	if status != "menunggu" {
		httpx.Err(w, r, 409, "usulan_decided")
		return
	}
	if _, err = tx.Exec(r.Context(), `UPDATE pekerjaan_kustom SET status='ditolak', alasan=NULLIF($2,''), diputuskan_oleh=$3, diputuskan_at=now() WHERE id=$1`,
		id, alasan, auth.From(r.Context()).UserID); err == nil {
		err = app.Audit(r.Context(), tx, "tolak", "pekerjaan", itoa(id), map[string]any{"alasan": alasan})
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
