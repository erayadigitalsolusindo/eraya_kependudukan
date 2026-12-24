package rumahtangga

import (
	"github.com/erakependudukan/backend/internal/app"
	"github.com/go-chi/chi/v5"
)

const slug = "rumah_tangga"

type Handler struct{ *app.Deps }

func New(d *app.Deps) *Handler { return &Handler{d} }

func (h *Handler) Register(r chi.Router) {
	r = r.With(h.RequireDesa) // data desa: wajib ada desa terpilih
	r.With(h.Need(slug, 1)).Get("/rumah-tangga", h.List)
	r.With(h.Need(slug, 1)).Get("/rumah-tangga/{id}", h.Get)
	r.With(h.Need(slug, 2)).Post("/rumah-tangga", h.Create)
	r.With(h.Need(slug, 2)).Put("/rumah-tangga/{id}", h.Update)
	r.With(h.Need(slug, 3)).Delete("/rumah-tangga/{id}", h.Delete)
	r.With(h.Need(slug, 2)).Post("/rumah-tangga/{id}/penghuni", h.PenghuniAdd)
	r.With(h.Need(slug, 2)).Delete("/rumah-tangga/{id}/penghuni/{pid}", h.PenghuniRemove)
	r.With(h.Need(slug, 1)).Get("/rumah-tangga/{id}/foto/{fid}", h.GetFoto)
	r.With(h.Need(slug, 2)).Post("/rumah-tangga/{id}/foto", h.AddFoto)
	r.With(h.Need(slug, 2)).Delete("/rumah-tangga/{id}/foto/{fid}", h.DeleteFoto)
}
