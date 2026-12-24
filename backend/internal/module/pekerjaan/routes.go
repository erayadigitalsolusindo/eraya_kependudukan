// Package pekerjaan mengelola pekerjaan "Lainnya" yang dinamis: usulan dari isian penduduk, disetujui Administrator desa.
package pekerjaan

import (
	"github.com/erakependudukan/backend/internal/app"
	"github.com/go-chi/chi/v5"
)

const slug = "pekerjaan"

type Handler struct{ *app.Deps }

func New(d *app.Deps) *Handler { return &Handler{d} }

func (h *Handler) Register(r chi.Router) {
	r = r.With(h.RequireDesa)
	// Pilihan yang sudah disetujui dibaca semua yang boleh melihat penduduk (untuk dropdown & label).
	r.With(h.Need("penduduk", 1)).Get("/pekerjaan/disetujui", h.Disetujui)
	r.With(h.Need(slug, 1)).Get("/pekerjaan/usulan", h.Usulan)
	r.With(h.Need(slug, 3)).Post("/pekerjaan/usulan/{id}/setujui", h.Setujui)
	r.With(h.Need(slug, 3)).Post("/pekerjaan/usulan/{id}/tolak", h.Tolak)
}
