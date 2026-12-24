package penduduk

import (
	"github.com/erakependudukan/backend/internal/app"
	"github.com/go-chi/chi/v5"
)

const slug = "penduduk"

type Handler struct{ *app.Deps }

func New(d *app.Deps) *Handler { return &Handler{d} }

func (h *Handler) Register(r chi.Router) {
	r.Get("/referensi", h.Referensi) // data statis, tidak terikat desa
	r = r.With(h.RequireDesa)        // data desa: wajib ada desa terpilih
	r.With(h.Need(slug, 1)).Get("/penduduk", h.List)
	// impor/ekspor (rute statis didahulukan chi dari /penduduk/{id})
	r.With(h.Need(slug, 1)).Get("/penduduk/impor/template", h.ImporTemplate)
	r.With(h.Need(slug, 1)).Get("/penduduk/impor", h.ImporDaftar)
	r.With(h.Need(slug, 2)).Post("/penduduk/impor/pratinjau", h.ImporPratinjau)
	r.With(h.Need(slug, 2)).Post("/penduduk/impor", h.Impor)
	r.With(h.Need(slug, 3)).Delete("/penduduk/impor/{id}", h.ImporBatal)
	r.With(h.Need(slug, 2)).Get("/penduduk/ekspor", h.Ekspor)
	r.With(h.Need(slug, 1)).Get("/penduduk/{id}", h.Get)
	r.With(h.Need(slug, 2)).Post("/penduduk", h.Create)
	r.With(h.Need(slug, 2)).Put("/penduduk/{id}", h.Update)
	r.With(h.Need(slug, 1)).Get("/penduduk/{id}/foto", h.GetFoto)
	r.With(h.Need(slug, 2)).Put("/penduduk/{id}/foto", h.PutFoto)
	r.With(h.Need(slug, 2)).Delete("/penduduk/{id}/foto", h.DeleteFoto)
	r.With(h.Need(slug, 1)).Get("/penduduk/{id}/ktp/{sisi}", h.GetKTP)
	r.With(h.Need(slug, 3)).Get("/penduduk/{id}/ktp/{sisi}/asli", h.UnduhKTP) // berkas asli tanpa watermark: hanya level 3
	r.With(h.Need(slug, 2)).Put("/penduduk/{id}/ktp/{sisi}", h.PutKTP)
	r.With(h.Need(slug, 2)).Delete("/penduduk/{id}/ktp/{sisi}", h.DeleteKTP)
}
