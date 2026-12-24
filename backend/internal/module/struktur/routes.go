// Package struktur mengelola struktur organisasi yang dinamis (unit/seksi/bidang berbentuk pohon beserta anggotanya).
package struktur

import (
	"github.com/erakependudukan/backend/internal/app"
	"github.com/go-chi/chi/v5"
)

const slug = "struktur"

type Handler struct{ *app.Deps }

func New(d *app.Deps) *Handler { return &Handler{d} }

func (h *Handler) Register(r chi.Router) {
	r = r.With(h.RequireDesa)
	r.With(h.Need(slug, 1)).Get("/struktur", h.Pohon)

	w := r.With(h.Need(slug, 2))
	w.Post("/struktur/unit", h.TambahUnit)
	w.Put("/struktur/unit/{id}", h.UbahUnit)
	w.Post("/struktur/anggota", h.TambahAnggota)
	w.Put("/struktur/anggota/{id}", h.UbahAnggota)
	w.Post("/struktur/anggota/{id}/berhenti", h.Berhenti)

	d := r.With(h.Need(slug, 3))
	d.Delete("/struktur/unit/{id}", h.HapusUnit)
	d.Delete("/struktur/anggota/{id}", h.HapusAnggota)
}
