package platform

import (
	"context"
	"fmt"
	"log"
	"strconv"

	"github.com/erakependudukan/backend/internal/tenant"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// NewTenantPG membuat pool runtime. Setiap kali koneksi dipinjam, `app.desa_id` diisi dari desa pada context
// (kosong bila tidak ada) sehingga kebijakan RLS selalu memakai desa request ini dan tidak bocor antar request.
func NewTenantPG(ctx context.Context, url string) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, err
	}
	cfg.BeforeAcquire = func(ctx context.Context, c *pgx.Conn) bool {
		v := ""
		if id := tenant.From(ctx); id > 0 {
			v = strconv.Itoa(id)
		}
		// Zona waktu sesi = zona desa, supaya current_date/age()/default kolom tanggal di SQL mengikuti desa.
		// Tanpa desa: UTC, karena batas partisi tahunan (ensure_year_partitions) dibuat dalam UTC dan tidak boleh bergeser.
		tz := "UTC"
		if z := tenant.ZoneName(ctx); tenant.ValidZone(z) {
			tz = z
		}
		_, err := c.Exec(ctx, "SELECT set_config('app.desa_id', $1, false), set_config('TimeZone', $2, false)", v, tz)
		return err == nil // false = koneksi dibuang dari pool
	}
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, err
	}
	return pool, pool.Ping(ctx)
}

// EnsureAppRole membuat/menyelaraskan role runtime non-superuser (dari DATABASE_URL) dan memberinya hak minimum.
// Dijalankan dengan koneksi pemilik skema (MIGRATE_DATABASE_URL) setiap start; idempotent.
// Role runtime tidak memiliki tabel sehingga tunduk pada RLS (FORCE) dan tidak bisa DDL.
func EnsureAppRole(ctx context.Context, admin *pgxpool.Pool, appURL string) error {
	pc, err := pgconn.ParseConfig(appURL)
	if err != nil {
		return err
	}
	role, pass := pc.User, pc.Password
	var exists bool
	if err := admin.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM pg_roles WHERE rolname=$1)", role).Scan(&exists); err != nil {
		return err
	}
	verb := "CREATE ROLE %I LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOBYPASSRLS PASSWORD %L"
	if exists {
		verb = "ALTER ROLE %I LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOBYPASSRLS PASSWORD %L"
	}
	var ddl string
	if err := admin.QueryRow(ctx, "SELECT format($1, $2::text, $3::text)", verb, role, pass).Scan(&ddl); err != nil {
		return err
	}
	if _, err := admin.Exec(ctx, ddl); err != nil {
		return fmt.Errorf("role %s: %w", role, err)
	}
	r := pgx.Identifier{role}.Sanitize()
	for _, s := range []string{
		"GRANT USAGE ON SCHEMA public TO " + r,
		"GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA public TO " + r,
		"REVOKE ALL ON schema_migrations FROM " + r,
		"GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA public TO " + r,
		"ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO " + r,
		"ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT USAGE, SELECT ON SEQUENCES TO " + r,
		"GRANT EXECUTE ON FUNCTION ensure_year_partitions(regclass, int, int) TO " + r,
		"GRANT EXECUTE ON FUNCTION ensure_int_year_partitions(regclass, int, int) TO " + r,
	} {
		if _, err := admin.Exec(ctx, s); err != nil {
			return fmt.Errorf("%s: %w", s, err)
		}
	}
	return nil
}

// WarnIfRLSBypassed memberi peringatan bila koneksi runtime superuser / BYPASSRLS (isolasi desa lewat RLS tidak aktif).
func WarnIfRLSBypassed(ctx context.Context, db *pgxpool.Pool) {
	var bypass bool
	if err := db.QueryRow(ctx, "SELECT rolsuper OR rolbypassrls FROM pg_roles WHERE rolname=current_user").Scan(&bypass); err == nil && bypass {
		log.Printf("PERINGATAN: role database runtime superuser/BYPASSRLS — RLS tidak aktif. Set MIGRATE_DATABASE_URL (pemilik) dan DATABASE_URL (role non-superuser).")
	}
}
