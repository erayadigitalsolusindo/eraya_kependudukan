// Package surat: layanan surat — template, penomoran, arsip, cetak/PDF. Semua per desa.
package surat

import (
	"github.com/erakependudukan/backend/internal/app"
	"github.com/go-chi/chi/v5"
)

const slug = "surat"

type Handler struct{ *app.Deps }

func New(d *app.Deps) *Handler { return &Handler{d} }

// Level hak akses modul: 1 lihat/cetak, 2 buat/terbitkan/kelola template & perangkat, 3 batalkan surat & hapus template/perangkat.
func (h *Handler) Register(r chi.Router) {
	r = r.With(h.RequireDesa)

	r.With(h.Need(slug, 1)).Get("/surat", h.List)
	r.With(h.Need(slug, 1)).Get("/surat/kode", h.Kode)
	r.With(h.Need(slug, 1)).Get("/surat/template", h.ListTemplate)
	r.With(h.Need(slug, 1)).Get("/surat/template/{id}", h.GetTemplate)
	r.With(h.Need(slug, 1)).Get("/surat/pamong", h.ListPamong)
	r.With(h.Need(slug, 1)).Get("/surat/profil", h.GetProfil)
	r.With(h.Need(slug, 1)).Get("/surat/{id}", h.Get)
	r.With(h.Need(slug, 1)).Get("/surat/{id}/cetak", h.Cetak)
	r.With(h.Need(slug, 1)).Get("/surat/{id}/pdf", h.PDF)

	r.With(h.Need(slug, 2)).Post("/surat/preview", h.Preview)
	r.With(h.Need(slug, 2)).Post("/surat", h.CreateDraft)
	r.With(h.Need(slug, 2)).Put("/surat/{id}", h.UpdateDraft)
	r.With(h.Need(slug, 2)).Delete("/surat/{id}", h.DeleteDraft)
	r.With(h.Need(slug, 2)).Post("/surat/{id}/terbitkan", h.Terbitkan)
	r.With(h.Need(slug, 3)).Post("/surat/{id}/batal", h.Batal)

	r.With(h.Need(slug, 2)).Post("/surat/template", h.CreateTemplate)
	r.With(h.Need(slug, 2)).Post("/surat/template/{id}/salin", h.CopyTemplate)
	r.With(h.Need(slug, 2)).Put("/surat/template/{id}", h.UpdateTemplate)
	r.With(h.Need(slug, 2)).Post("/surat/template/{id}/kembalikan", h.ResetTemplate)
	r.With(h.Need(slug, 3)).Delete("/surat/template/{id}", h.DeleteTemplate)

	r.With(h.Need(slug, 2)).Post("/surat/pamong", h.CreatePamong)
	r.With(h.Need(slug, 2)).Put("/surat/pamong/{id}", h.UpdatePamong)
	r.With(h.Need(slug, 3)).Delete("/surat/pamong/{id}", h.DeletePamong)
	r.With(h.Need(slug, 2)).Put("/surat/profil", h.UpdateProfil)
}
