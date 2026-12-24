// Package pengguna: manajemen pengguna, grup, dan hak akses per desa.
package pengguna

import (
	"github.com/erakependudukan/backend/internal/app"
	"github.com/go-chi/chi/v5"
)

const slug = "pengguna"

type Handler struct{ *app.Deps }

func New(d *app.Deps) *Handler { return &Handler{d} }

func (h *Handler) Register(r chi.Router) {
	r = r.With(h.RequireDesa)
	r.With(h.Need(slug, 1)).Get("/pengguna", h.ListUsers)
	r.With(h.Need(slug, 2)).Post("/pengguna", h.CreateUser)
	r.With(h.Need(slug, 2)).Put("/pengguna/{id}", h.UpdateUser)
	r.With(h.Need(slug, 2)).Post("/pengguna/{id}/password", h.ResetPassword)

	r.With(h.Need(slug, 1)).Get("/modul", h.ListModul)
	r.With(h.Need(slug, 1)).Get("/grup", h.ListGrup)
	r.With(h.Need(slug, 2)).Post("/grup", h.CreateGrup)
	r.With(h.Need(slug, 2)).Put("/grup/{id}", h.UpdateGrup)
	r.With(h.Need(slug, 3)).Delete("/grup/{id}", h.DeleteGrup)
}
