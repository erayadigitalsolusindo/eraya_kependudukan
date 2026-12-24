package wilayah

import (
	"net/http"
	"strings"

	"github.com/erakependudukan/backend/internal/app"
	"github.com/erakependudukan/backend/internal/httpx"
)

// List: daftar datar dusun/RW/RT beserta jumlah penduduk hidup dan keluarga.
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	rows, err := h.DB.Query(r.Context(), `
		SELECT w.id, w.parent_id, w.level, w.nama,
		  (SELECT count(*) FROM wilayah c WHERE c.parent_id=w.id) AS anak,
		  (SELECT count(*) FROM penduduk p WHERE p.wilayah_id=w.id AND p.status_dasar='hidup') AS penduduk,
		  (SELECT count(*) FROM keluarga k WHERE k.wilayah_id=w.id) AS keluarga
		FROM wilayah w ORDER BY w.level, w.urut, w.nama`)
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var id, level, anak, pend, kel int
		var parent *int
		var nama string
		if err := rows.Scan(&id, &parent, &level, &nama, &anak, &pend, &kel); err != nil {
			httpx.Err(w, r, 500, "internal_error")
			return
		}
		out = append(out, map[string]any{"id": id, "parent_id": parent, "level": level, "nama": nama,
			"jumlah_anak": anak, "jumlah_penduduk": pend, "jumlah_keluarga": kel})
	}
	httpx.JSON(w, 200, out)
}

type wilayahIn struct {
	ParentID *int   `json:"parent_id"`
	Level    int    `json:"level"`
	Nama     string `json:"nama"`
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var in wilayahIn
	if httpx.Decode(r, &in) != nil {
		httpx.Err(w, r, 400, "bad_request")
		return
	}
	in.Nama = strings.TrimSpace(in.Nama)
	if in.Nama == "" || in.Level < 1 || in.Level > 3 {
		httpx.Err(w, r, 422, "wilayah_input_invalid")
		return
	}
	if in.Level == 1 {
		in.ParentID = nil
	} else {
		if in.ParentID == nil {
			httpx.Err(w, r, 422, "parent_required")
			return
		}
		var pl int
		if err := h.DB.QueryRow(r.Context(), "SELECT level FROM wilayah WHERE id=$1", *in.ParentID).Scan(&pl); err != nil || pl != in.Level-1 {
			httpx.Err(w, r, 422, "parent_level_mismatch")
			return
		}
	}
	var id int
	err := h.DB.QueryRow(r.Context(), "INSERT INTO wilayah(parent_id,level,nama) VALUES($1,$2,$3) RETURNING id", in.ParentID, in.Level, in.Nama).Scan(&id)
	if app.IsUnique(err) {
		httpx.Err(w, r, 409, "wilayah_duplicate")
		return
	}
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	httpx.JSON(w, 201, map[string]any{"id": id})
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	id, ok := app.IDParam(r, "id")
	var in wilayahIn
	if !ok || httpx.Decode(r, &in) != nil || strings.TrimSpace(in.Nama) == "" {
		httpx.Err(w, r, 422, "name_required")
		return
	}
	tag, err := h.DB.Exec(r.Context(), "UPDATE wilayah SET nama=$1 WHERE id=$2", strings.TrimSpace(in.Nama), id)
	if app.IsUnique(err) {
		httpx.Err(w, r, 409, "wilayah_duplicate")
		return
	}
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	if tag.RowsAffected() == 0 {
		httpx.Err(w, r, 404, "wilayah_not_found")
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
	if r.URL.Query().Get("cascade") == "1" {
		h.deleteCascadeHTTP(w, r, id)
		return
	}
	var used bool
	h.DB.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM wilayah WHERE parent_id=$1)
		OR EXISTS(SELECT 1 FROM penduduk WHERE wilayah_id=$1) OR EXISTS(SELECT 1 FROM keluarga WHERE wilayah_id=$1)
		OR EXISTS(SELECT 1 FROM rumah_tangga WHERE wilayah_id=$1)`, id).Scan(&used)
	if used {
		httpx.Err(w, r, 409, "wilayah_in_use")
		return
	}
	tag, err := h.DB.Exec(r.Context(), "DELETE FROM wilayah WHERE id=$1", id)
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	if tag.RowsAffected() == 0 {
		httpx.Err(w, r, 404, "wilayah_not_found")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
