package bantuan

import (
	"errors"
	"io"
	"net/http"
	"strconv"

	"github.com/erakependudukan/backend/internal/app"
	"github.com/erakependudukan/backend/internal/auth"
	"github.com/erakependudukan/backend/internal/httpx"
	"github.com/jackc/pgx/v5"
)

const (
	maxFoto    = 2 << 20
	maxFotoPer = 6
)

var fotoTypes = map[string]bool{"image/jpeg": true, "image/png": true, "image/webp": true}

// ListFoto: id foto bukti satu penerima (isi gambar lewat GetFoto).
func (h *Handler) ListFoto(w http.ResponseWriter, r *http.Request) {
	pid, ok := app.IDParam(r, "pid")
	if !ok {
		httpx.Err(w, r, 400, "invalid_id")
		return
	}
	rows, err := h.DB.Query(r.Context(), `SELECT f.id, f.created_at::text, coalesce(u.nama,'') FROM bantuan_foto f
		LEFT JOIN users u ON u.id=f.diunggah_oleh WHERE f.penerima_id=$1 ORDER BY f.id`, pid)
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	defer rows.Close()
	data := []map[string]any{}
	for rows.Next() {
		var id int64
		var at, oleh string
		if rows.Scan(&id, &at, &oleh) != nil {
			httpx.Err(w, r, 500, "internal_error")
			return
		}
		data = append(data, map[string]any{"id": id, "waktu": at, "oleh": oleh})
	}
	httpx.JSON(w, 200, map[string]any{"data": data})
}

func (h *Handler) GetFoto(w http.ResponseWriter, r *http.Request) {
	pid, ok1 := app.IDParam(r, "pid")
	fid, ok2 := app.IDParam(r, "fid")
	if !ok1 || !ok2 {
		httpx.Err(w, r, 400, "invalid_id")
		return
	}
	var tipe string
	var data []byte
	err := h.DB.QueryRow(r.Context(), "SELECT tipe, data FROM bantuan_foto WHERE id=$1 AND penerima_id=$2", fid, pid).Scan(&tipe, &data)
	if errors.Is(err, pgx.ErrNoRows) {
		httpx.Err(w, r, 404, "bantuan_photo_not_found")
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

// AddFoto: badan = gambar mentah. Maks. 6 foto per penerima; tidak untuk penerima yang dibatalkan. Dicatat di audit_log.
func (h *Handler) AddFoto(w http.ResponseWriter, r *http.Request) {
	pid, ok := app.IDParam(r, "pid")
	if !ok {
		httpx.Err(w, r, 400, "invalid_id")
		return
	}
	data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxFoto+1))
	if err != nil || len(data) == 0 || len(data) > maxFoto {
		httpx.Err(w, r, 422, "bad_request")
		return
	}
	tipe := http.DetectContentType(data)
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
	var st string
	if tx.QueryRow(r.Context(), "SELECT status FROM bantuan_penerima WHERE id=$1 FOR UPDATE", pid).Scan(&st) != nil {
		httpx.Err(w, r, 404, "bantuan_recipient_not_found")
		return
	}
	if st == "batal" {
		httpx.Err(w, r, 409, "bantuan_already_cancelled")
		return
	}
	var n int
	tx.QueryRow(r.Context(), "SELECT count(*) FROM bantuan_foto WHERE penerima_id=$1", pid).Scan(&n)
	if n >= maxFotoPer {
		httpx.ErrP(w, r, 422, "bantuan_photo_limit", map[string]string{"max": strconv.Itoa(maxFotoPer)})
		return
	}
	var fid int64
	err = tx.QueryRow(r.Context(), "INSERT INTO bantuan_foto(penerima_id,tipe,data,diunggah_oleh) VALUES($1,$2,$3,$4) RETURNING id",
		pid, tipe, data, auth.From(r.Context()).UserID).Scan(&fid)
	if err == nil {
		err = app.Audit(r.Context(), tx, "foto_tambah", "bantuan_penerima", itoa(pid), map[string]any{"foto_id": fid})
	}
	if err == nil {
		err = tx.Commit(r.Context())
	}
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	httpx.JSON(w, 201, map[string]any{"id": fid})
}

func (h *Handler) DeleteFoto(w http.ResponseWriter, r *http.Request) {
	pid, ok1 := app.IDParam(r, "pid")
	fid, ok2 := app.IDParam(r, "fid")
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
	tag, err := tx.Exec(r.Context(), "DELETE FROM bantuan_foto WHERE id=$1 AND penerima_id=$2", fid, pid)
	if err == nil && tag.RowsAffected() > 0 {
		err = app.Audit(r.Context(), tx, "foto_hapus", "bantuan_penerima", itoa(pid), map[string]any{"foto_id": fid})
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
