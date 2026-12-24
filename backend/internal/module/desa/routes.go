// Package desa: pengelolaan desa (tenant) oleh admin platform, termasuk pembuatan admin desa.
package desa

import (
	"github.com/erakependudukan/backend/internal/app"
	"github.com/go-chi/chi/v5"
)

const slug = "desa"

type Handler struct{ *app.Deps }

func New(d *app.Deps) *Handler { return &Handler{d} }

func (h *Handler) Register(r chi.Router) {
	r = r.With(h.RequireSuper)
	r.With(h.Need(slug, 1)).Get("/desa", h.List)
	r.With(h.Need(slug, 2)).Post("/desa", h.Create)
	r.With(h.Need(slug, 2)).Put("/desa/{id}", h.Update)
	r.With(h.Need(slug, 3)).Delete("/desa/{id}", h.Delete)
}
