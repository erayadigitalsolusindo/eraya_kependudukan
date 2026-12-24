// Package audit menampilkan jejak perubahan data: daftar audit_log per desa dan riwayat gabungan
// per penduduk / keluarga (peristiwa + perubahan data).
package audit

import (
	"github.com/erakependudukan/backend/internal/app"
	"github.com/go-chi/chi/v5"
)

const slug = "audit"

type Handler struct{ *app.Deps }

func New(d *app.Deps) *Handler { return &Handler{d} }

func (h *Handler) Register(r chi.Router) {
	r = r.With(h.RequireDesa)
	r.With(h.Need(slug, 1)).Get("/audit", h.List)
	// Riwayat satu entitas mengikuti hak lihat modul entitasnya.
	r.With(h.Need("penduduk", 1)).Get("/penduduk/{id}/riwayat", h.RiwayatPenduduk)
	r.With(h.Need("keluarga", 1)).Get("/keluarga/{id}/riwayat", h.RiwayatKeluarga)
}
