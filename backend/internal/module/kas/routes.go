package kas

import (
	"github.com/erakependudukan/backend/internal/app"
	"github.com/go-chi/chi/v5"
)

const slug = "kas"

type Handler struct{ *app.Deps }

func New(d *app.Deps) *Handler { return &Handler{d} }

func (h *Handler) Register(r chi.Router) {
	r = r.With(h.RequireDesa)
	r.With(h.Need(slug, 1)).Get("/kas/ringkasan", h.Ringkasan)
	r.With(h.Need(slug, 1)).Get("/kas/transaksi", h.ListTransaksi)
	r.With(h.Need(slug, 2)).Post("/kas/transaksi", h.CreateTransaksi)
	r.With(h.Need(slug, 3)).Post("/kas/transaksi/{id}/batal", h.BatalTransaksi)
	r.With(h.Need(slug, 1)).Get("/kas/iuran-jenis", h.ListJenis)
	r.With(h.Need(slug, 2)).Post("/kas/iuran-jenis", h.CreateJenis)
	r.With(h.Need(slug, 2)).Put("/kas/iuran-jenis/{id}", h.UpdateJenis)
	r.With(h.Need(slug, 1)).Get("/kas/tagihan", h.ListTagihan)
	r.With(h.Need(slug, 2)).Post("/kas/tagihan/generate", h.GenerateTagihan)
	r.With(h.Need(slug, 2)).Post("/kas/tagihan/{id}/bayar", h.BayarTagihan)
}
