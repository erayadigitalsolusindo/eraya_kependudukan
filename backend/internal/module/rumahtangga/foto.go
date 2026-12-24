package rumahtangga

import (
	"errors"
	"io"
	"net/http"

	"github.com/erakependudukan/backend/internal/app"
	"github.com/erakependudukan/backend/internal/httpx"
	"github.com/jackc/pgx/v5"
)

const (
	maxFoto    = 2 << 20 // 2 MB per foto
	maxFotoPer = 8       // foto per rumah
)

var fotoTypes = map[string]bool{"image/jpeg": true, "image/png": true, "image/webp": true}

// GetFoto mengirim satu foto rumah (otentikasi via header, jadi klien mengambilnya sebagai blob).
func (h *Handler) GetFoto(w http.ResponseWriter, r *http.Request) {
	rid, ok1 := app.IDParam(r, "id")
	fid, ok2 := app.IDParam(r, "fid")
	if !ok1 || !ok2 {
		httpx.Err(w, r, 400, "invalid_id")
		return
	}
	var tipe string
	var data []byte
	err := h.DB.QueryRow(r.Context(), "SELECT tipe, data FROM rumah_tangga_foto WHERE id=$1 AND rumah_tangga_id=$2", fid, rid).Scan(&tipe, &data)
	if errors.Is(err, pgx.ErrNoRows) {
		httpx.Err(w, r, 404, "rumah_not_found")
		return
	}
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	w.Header().Set("Content-Type", tipe)
	w.Header().Set("Cache-Control", "private, max-age=3600")
	w.Write(data)
}

// AddFoto menambah foto. Badan permintaan = berkas gambar mentah (JPEG/PNG/WebP, maks 2 MB).
func (h *Handler) AddFoto(w http.ResponseWriter, r *http.Request) {
	rid, ok := app.IDParam(r, "id")
	if !ok {
		httpx.Err(w, r, 400, "invalid_id")
		return
	}
	data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxFoto+1))
	if err != nil || len(data) == 0 || len(data) > maxFoto {
		httpx.Err(w, r, 422, "bad_request")
		return
	}
	tipe := http.DetectContentType(data) // jangan percaya header klien
	if !fotoTypes[tipe] {
		httpx.Err(w, r, 422, "bad_request")
		return
	}
	tx, err := h.DB.Begin(r.Context())
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	defer tx.Rollback(r.Context())
	var one int
	if tx.QueryRow(r.Context(), "SELECT 1 FROM rumah_tangga WHERE id=$1 FOR UPDATE", rid).Scan(&one) != nil {
		httpx.Err(w, r, 404, "rumah_not_found")
		return
	}
	var n int
	tx.QueryRow(r.Context(), "SELECT count(*) FROM rumah_tangga_foto WHERE rumah_tangga_id=$1", rid).Scan(&n)
	if n >= maxFotoPer {
		httpx.ErrP(w, r, 422, "rumah_foto_limit", map[string]string{"max": "8"})
		return
	}
	var fid int64
	if err = tx.QueryRow(r.Context(), "INSERT INTO rumah_tangga_foto(rumah_tangga_id,tipe,data) VALUES($1,$2,$3) RETURNING id", rid, tipe, data).Scan(&fid); err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	if err = tx.Commit(r.Context()); err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	httpx.JSON(w, 201, map[string]any{"id": fid})
}

func (h *Handler) DeleteFoto(w http.ResponseWriter, r *http.Request) {
	rid, ok1 := app.IDParam(r, "id")
	fid, ok2 := app.IDParam(r, "fid")
	if !ok1 || !ok2 {
		httpx.Err(w, r, 400, "invalid_id")
		return
	}
	if _, err := h.DB.Exec(r.Context(), "DELETE FROM rumah_tangga_foto WHERE id=$1 AND rumah_tangga_id=$2", fid, rid); err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
