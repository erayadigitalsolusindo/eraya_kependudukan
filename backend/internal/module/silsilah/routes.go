package silsilah

import (
	"github.com/erakependudukan/backend/internal/app"
	"github.com/go-chi/chi/v5"
)

const slug = "penduduk"

type Handler struct{ *app.Deps }

func New(d *app.Deps) *Handler { return &Handler{d} }

func (h *Handler) Register(r chi.Router) {
	r = r.With(h.RequireDesa)
	r.With(h.Need(slug, 1)).Get("/silsilah/{id}", h.Get)
}
