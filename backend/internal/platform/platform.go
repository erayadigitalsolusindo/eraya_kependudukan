package platform

import (
	"context"
	"embed"
	"fmt"
	"sort"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

func NewPG(ctx context.Context, url string) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return nil, err
	}
	return pool, pool.Ping(ctx)
}

func NewRedis(ctx context.Context, url string) (*redis.Client, error) {
	opt, err := redis.ParseURL(url)
	if err != nil {
		return nil, err
	}
	rdb := redis.NewClient(opt)
	return rdb, rdb.Ping(ctx).Err()
}

// Migrate menjalankan file *.sql (urut nama) yang belum tercatat di schema_migrations.
func Migrate(ctx context.Context, pool *pgxpool.Pool, fs embed.FS) error {
	if _, err := pool.Exec(ctx, "CREATE TABLE IF NOT EXISTS schema_migrations (version text PRIMARY KEY, applied_at timestamptz NOT NULL DEFAULT now())"); err != nil {
		return err
	}
	entries, err := fs.ReadDir(".")
	if err != nil {
		return err
	}
	names := []string{}
	for _, e := range entries {
		if len(e.Name()) > 4 && e.Name()[len(e.Name())-4:] == ".sql" {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	for _, n := range names {
		var done bool
		if err := pool.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM schema_migrations WHERE version=$1)", n).Scan(&done); err != nil {
			return err
		}
		if done {
			continue
		}
		sqlb, err := fs.ReadFile(n)
		if err != nil {
			return err
		}
		tx, err := pool.Begin(ctx)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, string(sqlb)); err != nil {
			tx.Rollback(ctx)
			return fmt.Errorf("migrasi %s: %w", n, err)
		}
		if _, err := tx.Exec(ctx, "INSERT INTO schema_migrations(version) VALUES($1)", n); err != nil {
			tx.Rollback(ctx)
			return err
		}
		if err := tx.Commit(ctx); err != nil {
			return err
		}
	}
	return nil
}

// PartitionedTables: tabel log yang dipartisi tahunan (lihat migrasi 0004 / fungsi ensure_year_partitions).
var PartitionedTables = []string{"log_penduduk", "log_keluarga", "audit_log"}

// PartitionedByYearInt: dipartisi RANGE pada kolom tahun (smallint).
var PartitionedByYearInt = []string{"surat_arsip"}

// EnsurePartitions menyiapkan partisi tahun berjalan s.d. 2 tahun ke depan. Dipanggil saat start dan harian.
func EnsurePartitions(ctx context.Context, pool *pgxpool.Pool) error {
	y := time.Now().Year()
	for _, t := range PartitionedTables {
		if _, err := pool.Exec(ctx, "SELECT ensure_year_partitions($1::regclass, $2, $3)", t, y, y+2); err != nil {
			return fmt.Errorf("partisi %s: %w", t, err)
		}
	}
	for _, t := range PartitionedByYearInt { // tabel dengan kunci partisi `tahun` (smallint)
		if _, err := pool.Exec(ctx, "SELECT ensure_int_year_partitions($1::regclass, $2, $3)", t, y, y+2); err != nil {
			return fmt.Errorf("partisi %s: %w", t, err)
		}
	}
	return nil
}
