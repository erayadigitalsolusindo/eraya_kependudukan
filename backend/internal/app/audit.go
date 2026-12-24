package app

import (
	"context"
	"encoding/json"

	"github.com/erakependudukan/backend/internal/auth"
	"github.com/jackc/pgx/v5/pgconn"
)

// Execer dipenuhi pgx.Tx dan *pgxpool.Pool.
type Execer interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

// Audit menulis satu baris audit_log atas nama pengguna pada ctx. Panggil di dalam transaksi
// yang sama dengan perubahannya, supaya perubahan tanpa jejak tidak mungkin terjadi.
func Audit(ctx context.Context, q Execer, aksi, entitas, entitasID string, data any) error {
	b, err := json.Marshal(data)
	if err != nil {
		return err
	}
	_, err = q.Exec(ctx, "INSERT INTO audit_log(user_id,aksi,entitas,entitas_id,data) VALUES($1,$2,$3,$4,$5)",
		auth.From(ctx).UserID, aksi, entitas, entitasID, b)
	return err
}

// Diff membandingkan dua snapshot baris dan mengembalikan hanya kolom yang berbeda (lama, baru).
// Kolom di `skip` diabaikan; kolom di `mask` hanya dicatat sebagai "berubah" tanpa nilainya
// (data sensitif/terenkripsi tidak boleh bocor lewat jejak audit).
func Diff(old, cur map[string]any, skip, mask map[string]bool) (lama, baru map[string]any) {
	lama, baru = map[string]any{}, map[string]any{}
	seen := map[string]bool{}
	for k := range old {
		seen[k] = true
	}
	for k := range cur {
		seen[k] = true
	}
	for k := range seen {
		if skip[k] {
			continue
		}
		a, _ := json.Marshal(old[k])
		b, _ := json.Marshal(cur[k])
		if string(a) == string(b) {
			continue
		}
		if mask[k] {
			lama[k], baru[k] = "***", "***"
			continue
		}
		lama[k], baru[k] = old[k], cur[k]
	}
	return lama, baru
}
