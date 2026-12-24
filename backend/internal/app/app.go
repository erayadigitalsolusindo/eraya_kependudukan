// Package app memuat dependensi bersama yang disuntikkan ke setiap modul fitur.
package app

import (
	"context"
	"errors"
	"net/http"
	"strconv"

	"github.com/erakependudukan/backend/internal/auth"
	"github.com/erakependudukan/backend/internal/httpx"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Deps dibagikan ke semua modul. Modul baru cukup menanamkan *Deps pada handler-nya.
// PDF mengubah HTML menjadi PDF (diimplementasikan platform.Gotenberg).
type PDF interface {
	Enabled() bool
	HTMLToPDF(ctx context.Context, html string) ([]byte, error)
}

type Deps struct {
	DB    *pgxpool.Pool
	Auth  *auth.Service
	PDF   PDF
	Cache *Cache // cache hasil laporan (Redis)
}

// Module adalah kontrak modul fitur: mendaftarkan rutenya sendiri.
// Rute terproteksi didaftarkan pada router yang sudah memakai Auth.Middleware.
type Module interface {
	Register(r chi.Router)
}

// Need membatasi akses: level modul grup pengguna harus >= min (1 baca, 2 ubah, 3 hapus).
func (d *Deps) Need(slug string, min int) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			c := auth.From(r.Context())
			var lvl int
			err := d.DB.QueryRow(r.Context(), `SELECT ga.level FROM grup_akses ga JOIN modul m ON m.id=ga.modul_id
				WHERE ga.grup_id=$1 AND m.slug=$2 AND m.aktif`, c.GrupID, slug).Scan(&lvl)
			if err != nil || lvl < min {
				httpx.Err(w, r, http.StatusForbidden, "forbidden")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// IDParam membaca parameter rute bertipe bilangan bulat positif.
func IDParam(r *http.Request, name string) (int64, bool) {
	v, err := strconv.ParseInt(chi.URLParam(r, name), 10, 64)
	return v, err == nil && v > 0
}

func IsUnique(err error) bool {
	var pe *pgconn.PgError
	return errors.As(err, &pe) && pe.Code == "23505"
}

// UniqueName mengembalikan nama constraint unik yang dilanggar ("" bila bukan pelanggaran unik).
func UniqueName(err error) string {
	var pe *pgconn.PgError
	if errors.As(err, &pe) && pe.Code == "23505" {
		return pe.ConstraintName
	}
	return ""
}
