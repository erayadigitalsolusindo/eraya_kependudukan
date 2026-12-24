package kualitas

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/erakependudukan/backend/internal/httpx"
	"github.com/erakependudukan/backend/internal/tenant"
	"github.com/go-chi/chi/v5"
)

// from menyusun FROM + WHERE dasar per entitas (penduduk: hanya yang hidup).
func (r Rule) from() string {
	if r.Entitas == "keluarga" {
		return `FROM keluarga k WHERE (` + r.Cond + `)`
	}
	return `FROM penduduk p LEFT JOIN penduduk_detail d ON d.penduduk_id=p.id WHERE p.status_dasar='hidup' AND (` + r.Cond + `)`
}

// Ringkasan: jumlah temuan per aturan (cache Redis ±60 dtk per desa; ?fresh=1 untuk menghitung ulang).
func (h *Handler) Ringkasan(w http.ResponseWriter, r *http.Request) {
	fresh := r.URL.Query().Get("fresh") == "1"
	key := "kualitas:" + strconv.Itoa(tenant.From(r.Context()))
	b, err := h.Cache.Remember(r.Context(), key, 60*time.Second, fresh, func() (any, error) {
		parts := make([]string, len(Rules))
		for i, ru := range Rules {
			parts[i] = `SELECT '` + ru.Kode + `', count(*) ` + ru.from()
		}
		rows, err := h.DB.Query(r.Context(), strings.Join(parts, " UNION ALL "))
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		jml := map[string]int{}
		for rows.Next() {
			var k string
			var n int
			if err := rows.Scan(&k, &n); err != nil {
				return nil, err
			}
			jml[k] = n
		}
		if err := rows.Err(); err != nil {
			return nil, err
		}
		out := make([]map[string]any, len(Rules))
		for i, ru := range Rules {
			out[i] = map[string]any{"kode": ru.Kode, "tingkat": ru.Tingkat, "entitas": ru.Entitas, "jumlah": jml[ru.Kode]}
		}
		return map[string]any{"data": out, "dihitung": time.Now()}, nil
	})
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Write(b)
}

// Daftar: baris temuan satu aturan, berhalaman.
func (h *Handler) Daftar(w http.ResponseWriter, r *http.Request) {
	ru, ok := ruleByKode(chi.URLParam(r, "kode"))
	if !ok {
		httpx.Err(w, r, 404, "not_found")
		return
	}
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	if page < 1 {
		page = 1
	}
	const size = 25
	info := ru.Info
	if info == "" {
		info = `''`
	}
	var total int
	h.DB.QueryRow(r.Context(), "SELECT count(*) "+ru.from()).Scan(&total)
	var q string
	if ru.Entitas == "keluarga" {
		q = `SELECT k.id, k.no_kk, coalesce((SELECT nama FROM penduduk h WHERE h.id=k.kepala_penduduk_id),''), '', ` + info + ` ` + ru.from() + ` ORDER BY k.no_kk LIMIT $1 OFFSET $2`
	} else {
		q = `SELECT p.id, p.nik, p.nama, coalesce((SELECT no_kk FROM keluarga k WHERE k.id=p.keluarga_id),''), ` + info + ` ` + ru.from() + ` ORDER BY p.nama, p.id LIMIT $1 OFFSET $2`
	}
	rows, err := h.DB.Query(r.Context(), q, size, (page-1)*size)
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	defer rows.Close()
	data := []map[string]any{}
	for rows.Next() {
		var id int64
		var a, b, c, inf string
		if err := rows.Scan(&id, &a, &b, &c, &inf); err != nil {
			httpx.Err(w, r, 500, "internal_error")
			return
		}
		if ru.Entitas == "keluarga" {
			data = append(data, map[string]any{"id": id, "no_kk": a, "kepala": b, "info": inf})
		} else {
			data = append(data, map[string]any{"id": id, "nik": a, "nama": b, "no_kk": c, "info": inf})
		}
	}
	httpx.JSON(w, 200, map[string]any{"kode": ru.Kode, "tingkat": ru.Tingkat, "entitas": ru.Entitas, "data": data, "total": total, "page": page, "size": size})
}
