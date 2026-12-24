package mutasi

import (
	"github.com/erakependudukan/backend/internal/app"
	"github.com/go-chi/chi/v5"
)

const slug = "mutasi"

type Handler struct{ *app.Deps }

func New(d *app.Deps) *Handler { return &Handler{d} }

func (h *Handler) Register(r chi.Router) {
	r = r.With(h.RequireDesa) // data desa: wajib ada desa terpilih
	r.With(h.Need(slug, 1)).Get("/mutasi", h.List)
	r.With(h.Need(slug, 2)).Post("/mutasi/masuk", h.Masuk)
	r.With(h.Need(slug, 2)).Post("/mutasi/status", h.Status)
	r.With(h.Need(slug, 3)).Delete("/mutasi/status/{pid}", h.Batal)
}
