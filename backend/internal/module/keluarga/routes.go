package keluarga

import (
	"github.com/erakependudukan/backend/internal/app"
	"github.com/go-chi/chi/v5"
)

const slug = "keluarga"

type Handler struct{ *app.Deps }

func New(d *app.Deps) *Handler { return &Handler{d} }

func (h *Handler) Register(r chi.Router) {
	r = r.With(h.RequireDesa) // data desa: wajib ada desa terpilih
	r.With(h.Need(slug, 1)).Get("/keluarga", h.List)
	r.With(h.Need(slug, 1)).Get("/keluarga/{id}", h.Get)
	r.With(h.Need(slug, 2)).Post("/keluarga", h.Create)
	r.With(h.Need(slug, 2)).Put("/keluarga/{id}", h.Update)
	r.With(h.Need(slug, 3)).Delete("/keluarga/{id}", h.Delete)
	r.With(h.Need(slug, 2)).Post("/keluarga/{id}/anggota", h.AnggotaAdd)
	r.With(h.Need(slug, 2)).Put("/keluarga/{id}/anggota/{pid}", h.AnggotaUpdate)
	r.With(h.Need(slug, 2)).Delete("/keluarga/{id}/anggota/{pid}", h.AnggotaRemove)
	r.With(h.Need(slug, 2)).Post("/keluarga/{id}/ganti-kepala", h.GantiKepala)
	r.With(h.Need(slug, 2)).Post("/keluarga/{id}/pindah", h.Pindah)
	r.With(h.Need(slug, 2)).Post("/keluarga/{id}/pecah", h.Pecah)
	r.With(h.Need(slug, 2)).Post("/keluarga/{id}/gabung", h.Gabung)
}
