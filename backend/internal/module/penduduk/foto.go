package penduduk

import (
	"errors"
	"io"
	"net/http"

	"github.com/erakependudukan/backend/internal/app"
	"github.com/erakependudukan/backend/internal/httpx"
	"github.com/jackc/pgx/v5"
)

const maxFoto = 2 << 20 // 2 MB

var fotoTypes = map[string]bool{"image/jpeg": true, "image/png": true, "image/webp": true}

// GetFoto mengirim pas foto (otentikasi via header, jadi klien mengambilnya sebagai blob).
func (h *Handler) GetFoto(w http.ResponseWriter, r *http.Request) {
	id, ok := app.IDParam(r, "id")
	if !ok {
		httpx.Err(w, r, 400, "invalid_id")
		return
	}
	var tipe string
	var data []byte
	err := h.DB.QueryRow(r.Context(), "SELECT tipe, data FROM penduduk_foto WHERE penduduk_id=$1", id).Scan(&tipe, &data)
	if errors.Is(err, pgx.ErrNoRows) {
		httpx.Err(w, r, 404, "penduduk_not_found")
		return
	}
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	w.Header().Set("Content-Type", tipe)
	w.Header().Set("Cache-Control", "private, no-cache")
	w.Write(data)
}

// PutFoto menyimpan/mengganti pas foto. Badan permintaan = berkas gambar mentah (JPEG/PNG/WebP, maks 2 MB).
func (h *Handler) PutFoto(w http.ResponseWriter, r *http.Request) {
	id, ok := app.IDParam(r, "id")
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
	var exists bool
	if h.DB.QueryRow(r.Context(), "SELECT EXISTS(SELECT 1 FROM penduduk WHERE id=$1)", id).Scan(&exists) != nil || !exists {
		httpx.Err(w, r, 404, "penduduk_not_found")
		return
	}
	if _, err = h.DB.Exec(r.Context(), `INSERT INTO penduduk_foto(penduduk_id,tipe,data) VALUES($1,$2,$3)
		ON CONFLICT (penduduk_id) DO UPDATE SET tipe=EXCLUDED.tipe, data=EXCLUDED.data, updated_at=now()`, id, tipe, data); err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) DeleteFoto(w http.ResponseWriter, r *http.Request) {
	id, ok := app.IDParam(r, "id")
	if !ok {
		httpx.Err(w, r, 400, "invalid_id")
		return
	}
	if _, err := h.DB.Exec(r.Context(), "DELETE FROM penduduk_foto WHERE penduduk_id=$1", id); err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
