// Package laporan: statistik & laporan kependudukan (ringkasan, statistik kategori, piramida, rekap mutasi bulanan, per wilayah)
// serta buku administrasi desa (bumindes.go: induk, mutasi, rekap akhir bulan, KTP & KK).
// Hanya-baca; semua angka dihitung dari data hidup/log di bawah RLS desa aktif. Hasil di-cache singkat di Redis.
package laporan

import (
	"fmt"
	"net/http"
	"time"

	"github.com/erakependudukan/backend/internal/app"
	"github.com/erakependudukan/backend/internal/httpx"
	"github.com/erakependudukan/backend/internal/tenant"
	"github.com/go-chi/chi/v5"
)

const slug = "laporan"

const cacheTTL = 60 * time.Second

type Handler struct{ *app.Deps }

func New(d *app.Deps) *Handler { return &Handler{d} }

func (h *Handler) Register(r chi.Router) {
	r = r.With(h.RequireDesa, h.Need(slug, 1))
	r.Get("/laporan/ringkasan", h.Ringkasan)
	r.Get("/laporan/statistik", h.Statistik)
	r.Get("/laporan/piramida", h.Piramida)
	r.Get("/laporan/mutasi", h.Mutasi)
	r.Get("/laporan/wilayah", h.Wilayah)
	r.Get("/laporan/bantuan", h.Bantuan)

	// Buku administrasi memuat NIK & nama: wajib juga berhak baca modul penduduk, dan tidak di-cache.
	b := r.With(h.Need("penduduk", 1))
	b.Get("/laporan/bumindes/induk", h.BukuInduk)
	b.Get("/laporan/bumindes/mutasi", h.BukuMutasi)
	b.Get("/laporan/bumindes/sementara", h.BukuSementara)
	b.Get("/laporan/bumindes/rekap", h.BukuRekap)
	b.Get("/laporan/bumindes/ktp", h.BukuKTP)
	b.Get("/laporan/bumindes/kk", h.BukuKK)
}

// respond menjalankan `fn` lewat cache (kunci = desa + nama + parameter); `?fresh=1` melewati cache.
func (h *Handler) respond(w http.ResponseWriter, r *http.Request, name, params string, fn func() (any, error)) {
	key := fmt.Sprintf("lap:%d:%s:%s", tenant.From(r.Context()), name, params)
	b, err := h.Cache.Remember(r.Context(), key, cacheTTL, r.URL.Query().Get("fresh") == "1", fn)
	if err != nil {
		if code, ok := err.(codeError); ok {
			httpx.Err(w, r, 422, string(code))
			return
		}
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Write(b)
}

// codeError: galat validasi yang dipetakan ke kode i18n.
type codeError string

func (e codeError) Error() string { return string(e) }
