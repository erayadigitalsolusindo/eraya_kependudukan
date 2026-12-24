// Package kualitas mendeteksi data kependudukan yang janggal/tidak lengkap ("Data Perlu Diperbaiki").
// Aturan berupa kondisi SQL murni (lihat rules.go): hanya baca, tidak mengubah data, dan tunduk pada RLS desa aktif.
package kualitas

import (
	"github.com/erakependudukan/backend/internal/app"
	"github.com/go-chi/chi/v5"
)

const slug = "kualitas"

type Handler struct{ *app.Deps }

func New(d *app.Deps) *Handler { return &Handler{d} }

func (h *Handler) Register(r chi.Router) {
	r = r.With(h.RequireDesa)
	r.With(h.Need(slug, 1)).Get("/kualitas", h.Ringkasan)
	r.With(h.Need(slug, 1)).Get("/kualitas/{kode}", h.Daftar)
}
