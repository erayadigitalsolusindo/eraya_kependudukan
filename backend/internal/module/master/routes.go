// Package master mengelola master data referensi (pendidikan, cacat, asuransi, dst.) yang dinamis.
// Hanya Administrator platform yang menambah/mengubah pilihan; desa mengajukan permohonan kepadanya.
package master

import (
	"context"
	"log"
	"time"

	"github.com/erakependudukan/backend/internal/app"
	"github.com/erakependudukan/backend/internal/domain"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const slug = "master"

type Handler struct{ *app.Deps }

func New(d *app.Deps) *Handler { return &Handler{d} }

func (h *Handler) Register(r chi.Router) {
	r.Get("/master", h.List) // dibaca semua pengguna (dropdown & label)

	r.With(h.RequireDesa, h.Need(slug, 2)).Post("/master/permohonan", h.Ajukan)
	r.With(h.Need(slug, 1)).Get("/master/permohonan", h.Permohonan)

	s := r.With(h.RequireSuper, h.Need(slug, 3))
	s.Post("/master/permohonan/{id}/selesai", h.Selesai)
	s.Post("/master/permohonan/{id}/tolak", h.Tolak)
	s.Post("/master/{kelompok}", h.Tambah)
	s.Put("/master/{kelompok}/{kode}", h.Ubah)
}

// Load memuat master_data ke memori (domain.SetRefs). Dipanggil saat start, setelah perubahan, dan berkala.
func Load(ctx context.Context, db *pgxpool.Pool) error {
	rows, err := db.Query(ctx, "SELECT kelompok, kode, nama_id, nama_en, aktif, urut FROM master_data ORDER BY kelompok, urut, kode")
	if err != nil {
		return err
	}
	defer rows.Close()
	m := map[string][]domain.RefItem{}
	for rows.Next() {
		var g string
		var it domain.RefItem
		if err := rows.Scan(&g, &it.Kode, &it.NamaID, &it.NamaEN, &it.Aktif, &it.Urut); err != nil {
			return err
		}
		m[g] = append(m[g], it)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	domain.SetRefs(m)
	return nil
}

// Refresh memuat ulang secara berkala agar beberapa instance API tetap selaras.
func Refresh(ctx context.Context, db *pgxpool.Pool, every time.Duration) {
	go func() {
		t := time.NewTicker(every)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				if err := Load(ctx, db); err != nil {
					log.Printf("master data: muat ulang gagal: %v", err)
				}
			}
		}
	}()
}
