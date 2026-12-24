package wilayah

import (
	"context"
	"net/http"
	"strconv"

	"github.com/erakependudukan/backend/internal/app"
	"github.com/erakependudukan/backend/internal/httpx"
	"github.com/jackc/pgx/v5"
)

func ids[T int | int64](ctx context.Context, tx pgx.Tx, sql string, args ...any) ([]T, error) {
	rows, err := tx.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []T{}
	for rows.Next() {
		var v T
		if err := rows.Scan(&v); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

// deleteCascade menghapus wilayah beserta seluruh sub-wilayahnya dan SEMUA data yang terkait
// (keluarga, penduduk beserta log/surat/foto/KTP, rumah tangga, aduan, tagihan iuran) dalam satu transaksi.
// Hanya berlaku pada desa aktif (RLS). Mengembalikan ringkasan jumlah yang terhapus; found=false bila wilayah tidak ada.
func (h *Handler) deleteCascade(ctx context.Context, id int64) (summary map[string]int, found bool, err error) {
	tx, err := h.DB.Begin(ctx)
	if err != nil {
		return nil, false, err
	}
	defer tx.Rollback(ctx)

	w, err := ids[int](ctx, tx, `WITH RECURSIVE t AS (
			SELECT id FROM wilayah WHERE id=$1
			UNION ALL SELECT c.id FROM wilayah c JOIN t ON c.parent_id=t.id)
		SELECT id FROM t`, id)
	if err != nil {
		return nil, false, err
	}
	if len(w) == 0 {
		return nil, false, nil
	}
	k, err := ids[int64](ctx, tx, "SELECT id FROM keluarga WHERE wilayah_id = ANY($1)", w)
	if err != nil {
		return nil, true, err
	}
	p, err := ids[int64](ctx, tx, "SELECT id FROM penduduk WHERE wilayah_id = ANY($1) OR keluarga_id = ANY($2)", w, k)
	if err != nil {
		return nil, true, err
	}
	rt, err := ids[int64](ctx, tx, "SELECT id FROM rumah_tangga WHERE wilayah_id = ANY($1)", w)
	if err != nil {
		return nil, true, err
	}

	// Urutan penting: rujukan silang dilepas dulu, lalu anak sebelum induk.
	steps := []struct {
		sql  string
		args []any
	}{
		{"DELETE FROM aduan WHERE wilayah_id = ANY($1) OR penduduk_id = ANY($2)", []any{w, p}}, // riwayat & foto aduan ikut (cascade)
		{"UPDATE wilayah SET kepala_penduduk_id=NULL WHERE kepala_penduduk_id = ANY($1)", []any{p}},
		{"UPDATE keluarga SET kepala_penduduk_id=NULL WHERE kepala_penduduk_id = ANY($1) OR id = ANY($2)", []any{p, k}},
		{"UPDATE penduduk SET rumah_tangga_id=NULL WHERE rumah_tangga_id = ANY($1)", []any{rt}},
		{"DELETE FROM log_keluarga WHERE keluarga_id = ANY($1) OR penduduk_id = ANY($2)", []any{k, p}},
		{"DELETE FROM log_penduduk WHERE penduduk_id = ANY($1)", []any{p}},
		{"DELETE FROM surat_arsip WHERE penduduk_id = ANY($1)", []any{p}},
		{"DELETE FROM penduduk WHERE id = ANY($1)", []any{p}}, // detail, foto, KTP ikut (cascade)
		{"DELETE FROM keluarga WHERE id = ANY($1)", []any{k}}, // tagihan iuran ikut (cascade)
		{"DELETE FROM rumah_tangga WHERE id = ANY($1)", []any{rt}},
		{"DELETE FROM wilayah WHERE id = ANY($1)", []any{w}},
	}
	for _, st := range steps {
		if _, err := tx.Exec(ctx, st.sql, st.args...); err != nil {
			return nil, true, err
		}
	}
	summary = map[string]int{"wilayah": len(w), "keluarga": len(k), "penduduk": len(p), "rumah_tangga": len(rt)}
	if err := app.Audit(ctx, tx, "hapus_berantai", "wilayah", strconv.FormatInt(id, 10), summary); err != nil {
		return nil, true, err
	}
	return summary, true, tx.Commit(ctx)
}

// deleteCascadeHTTP: DELETE /wilayah/{id}?cascade=1 — dipanggil dari Delete.
func (h *Handler) deleteCascadeHTTP(w http.ResponseWriter, r *http.Request, id int64) {
	summary, found, err := h.deleteCascade(r.Context(), id)
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	if !found {
		httpx.Err(w, r, 404, "wilayah_not_found")
		return
	}
	httpx.JSON(w, 200, summary)
}
