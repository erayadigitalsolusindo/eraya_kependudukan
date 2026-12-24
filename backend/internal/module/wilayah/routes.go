package wilayah

import (
	"github.com/erakependudukan/backend/internal/app"
	"github.com/go-chi/chi/v5"
)

const slug = "wilayah" // slug modul pada tabel modul (hak akses)

type Handler struct{ *app.Deps }

func New(d *app.Deps) *Handler { return &Handler{d} }

func (h *Handler) Register(r chi.Router) {
	r = r.With(h.RequireDesa) // data desa: wajib ada desa terpilih
	r.With(h.Need(slug, 1)).Get("/wilayah", h.List)
	r.With(h.Need(slug, 2)).Post("/wilayah", h.Create)
	r.With(h.Need(slug, 2)).Put("/wilayah/{id}", h.Update)
	r.With(h.Need(slug, 3)).Delete("/wilayah/{id}", h.Delete)
}
