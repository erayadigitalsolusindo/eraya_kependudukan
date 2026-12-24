package aduan

import (
	"github.com/erakependudukan/backend/internal/app"
	"github.com/go-chi/chi/v5"
)

const slug = "aduan"

type Handler struct{ *app.Deps }

func New(d *app.Deps) *Handler { return &Handler{d} }

func (h *Handler) Register(r chi.Router) {
	r = r.With(h.RequireDesa)
	r.With(h.Need(slug, 1)).Get("/aduan", h.List)
	r.With(h.Need(slug, 1)).Get("/aduan/{id}", h.Get)
	r.With(h.Need(slug, 2)).Post("/aduan", h.Create)
	r.With(h.Need(slug, 2)).Post("/aduan/{id}/status", h.UbahStatus)
	r.With(h.Need(slug, 1)).Get("/aduan/{id}/foto/{fid}", h.GetFoto)
	r.With(h.Need(slug, 2)).Post("/aduan/{id}/foto", h.AddFoto)
	r.With(h.Need(slug, 3)).Delete("/aduan/{id}/foto/{fid}", h.DeleteFoto)
}
