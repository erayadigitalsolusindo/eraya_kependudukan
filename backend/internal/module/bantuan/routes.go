// Package bantuan mencatat program bantuan beserta penerimanya (siapa, kapan, berapa, dan petugas pencatat) secara transparan.
package bantuan

import (
	"github.com/erakependudukan/backend/internal/app"
	"github.com/go-chi/chi/v5"
)

const slug = "bantuan"

type Handler struct{ *app.Deps }

func New(d *app.Deps) *Handler { return &Handler{d} }

func (h *Handler) Register(r chi.Router) {
	r = r.With(h.RequireDesa)
	rd := r.With(h.Need(slug, 1))
	rd.Get("/bantuan", h.List)
	rd.Get("/bantuan/warga", h.PerWarga)
	rd.Get("/bantuan/{id}", h.Get)
	rd.Get("/bantuan/{id}/penerima", h.Penerima)
	rd.Get("/bantuan/penerima/{pid}/riwayat", h.Riwayat)
	rd.Get("/bantuan/penerima/{pid}/foto", h.ListFoto)
	rd.Get("/bantuan/penerima/{pid}/foto/{fid}", h.GetFoto)

	w := r.With(h.Need(slug, 2))
	w.Post("/bantuan", h.Create)
	w.Put("/bantuan/{id}", h.Update)
	w.Post("/bantuan/{id}/penerima", h.Daftar)
	w.Post("/bantuan/penerima/{pid}/salurkan", h.Salurkan)
	w.Post("/bantuan/penerima/{pid}/foto", h.AddFoto)
	w.Delete("/bantuan/penerima/{pid}/foto/{fid}", h.DeleteFoto)

	r.With(h.Need(slug, 3)).Post("/bantuan/penerima/{pid}/batal", h.Batal)
}
