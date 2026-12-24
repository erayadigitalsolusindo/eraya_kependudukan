package penduduk

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/erakependudukan/backend/internal/app"
	"github.com/erakependudukan/backend/internal/auth"
	"github.com/erakependudukan/backend/internal/httpx"
	"github.com/jackc/pgx/v5/pgconn"
)

// ImporDaftar: riwayat impor desa ini (terbaru dulu).
func (h *Handler) ImporDaftar(w http.ResponseWriter, r *http.Request) {
	rows, err := h.DB.Query(r.Context(), `SELECT b.id, b.nama_file, b.jumlah_penduduk, b.jumlah_keluarga, b.jumlah_wilayah, b.dilewati, b.status,
		b.created_at, coalesce(u.nama,''), b.dibatalkan_at, coalesce(u2.nama,'')
		FROM impor_batch b LEFT JOIN users u ON u.id=b.created_by LEFT JOIN users u2 ON u2.id=b.dibatalkan_oleh
		ORDER BY b.id DESC LIMIT 100`)
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	defer rows.Close()
	data := []map[string]any{}
	for rows.Next() {
		var id int64
		var nama, status, oleh, batalOleh string
		var np, nk, nw, lw int
		var at time.Time
		var batalAt *time.Time
		if err := rows.Scan(&id, &nama, &np, &nk, &nw, &lw, &status, &at, &oleh, &batalAt, &batalOleh); err != nil {
			httpx.Err(w, r, 500, "internal_error")
			return
		}
		data = append(data, map[string]any{"id": id, "nama_file": nama, "penduduk": np, "keluarga": nk, "wilayah": nw, "dilewati": lw,
			"status": status, "waktu": at, "oleh": oleh, "dibatalkan_at": batalAt, "dibatalkan_oleh": batalOleh})
	}
	httpx.JSON(w, 200, map[string]any{"data": data})
}

// ImporBatal membatalkan satu impor: menghapus penduduk/KK/wilayah yang dibuatnya, asalkan belum diubah atau dipakai.
// Penolakan (409) tidak mengubah apa pun. NIK yang dihapus disimpan pada audit_log.
func (h *Handler) ImporBatal(w http.ResponseWriter, r *http.Request) {
	id, ok := app.IDParam(r, "id")
	if !ok {
		httpx.Err(w, r, 400, "invalid_id")
		return
	}
	ctx := r.Context()
	tx, err := h.DB.Begin(ctx)
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	defer tx.Rollback(ctx)

	var status, nama string
	if err := tx.QueryRow(ctx, "SELECT status, nama_file FROM impor_batch WHERE id=$1 FOR UPDATE", id).Scan(&status, &nama); err != nil {
		httpx.Err(w, r, 404, "import_not_found")
		return
	}
	if status != "selesai" {
		httpx.Err(w, r, 409, "import_already_cancelled")
		return
	}

	// penjaga: data hasil impor sudah dipakai/diubah?
	cek := []struct{ kode, sql string }{
		{"import_blocked_events", `SELECT count(*) FROM log_penduduk l JOIN penduduk p ON p.id=l.penduduk_id WHERE p.impor_id=$1`},
		{"import_blocked_edited", `SELECT count(*) FROM audit_log a WHERE (
				(a.entitas='penduduk' AND a.entitas_id IN (SELECT id::text FROM penduduk WHERE impor_id=$1))
			 OR (a.entitas='keluarga' AND a.entitas_id IN (SELECT id::text FROM keluarga WHERE impor_id=$1)))
			AND a.aksi IN ('update','batal_peristiwa','hapus')`},
		{"import_blocked_family", `SELECT count(*) FROM penduduk q JOIN keluarga k ON k.id=q.keluarga_id
			WHERE k.impor_id=$1 AND q.impor_id IS DISTINCT FROM $1`},
		{"import_blocked_used", `SELECT
			(SELECT count(*) FROM penduduk_foto f JOIN penduduk p ON p.id=f.penduduk_id WHERE p.impor_id=$1)
		  + (SELECT count(*) FROM penduduk_ktp f JOIN penduduk p ON p.id=f.penduduk_id WHERE p.impor_id=$1)
		  + (SELECT count(*) FROM penduduk p WHERE p.impor_id=$1 AND p.rumah_tangga_id IS NOT NULL)
		  + (SELECT count(*) FROM iuran_tagihan t JOIN keluarga k ON k.id=t.keluarga_id WHERE k.impor_id=$1)
		  + (SELECT count(*) FROM log_keluarga l JOIN keluarga k ON k.id=l.keluarga_id
		       WHERE k.impor_id=$1 AND l.kode_peristiwa NOT IN (1,2) )
		  + (SELECT count(*) FROM penduduk p WHERE p.impor_id=$1 AND p.status_dasar <> 'hidup')`},
	}
	for _, c := range cek {
		var n int
		if err := tx.QueryRow(ctx, c.sql, id).Scan(&n); err != nil {
			httpx.Err(w, r, 500, "internal_error")
			return
		}
		if n > 0 {
			httpx.ErrP(w, r, 409, c.kode, map[string]string{"n": strconv.Itoa(n)})
			return
		}
	}

	// jejak sebelum dihapus
	rows, err := tx.Query(ctx, "SELECT nik FROM penduduk WHERE impor_id=$1 ORDER BY id", id)
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	niks := []string{}
	for rows.Next() {
		var n string
		if rows.Scan(&n) == nil {
			niks = append(niks, n)
		}
	}
	rows.Close()
	var nKK, nWil int
	tx.QueryRow(ctx, "SELECT (SELECT count(*) FROM keluarga WHERE impor_id=$1), (SELECT count(*) FROM wilayah WHERE impor_id=$1)", id).Scan(&nKK, &nWil)

	steps := []string{
		"UPDATE keluarga SET kepala_penduduk_id=NULL WHERE impor_id=$1",
		"UPDATE penduduk SET keluarga_id=NULL, hubungan_keluarga=NULL WHERE impor_id=$1",
		"DELETE FROM log_keluarga WHERE keluarga_id IN (SELECT id FROM keluarga WHERE impor_id=$1)",
		"DELETE FROM log_keluarga WHERE penduduk_id IN (SELECT id FROM penduduk WHERE impor_id=$1)",
		"DELETE FROM keluarga WHERE impor_id=$1",
		"DELETE FROM penduduk WHERE impor_id=$1", // penduduk_detail ikut terhapus (cascade)
		"DELETE FROM wilayah WHERE impor_id=$1 AND level=3",
		"DELETE FROM wilayah WHERE impor_id=$1 AND level=2",
		"DELETE FROM wilayah WHERE impor_id=$1 AND level=1",
	}
	for _, s := range steps {
		if _, err := tx.Exec(ctx, s, id); err != nil {
			if isFK(err) { // masih dirujuk data lain (mis. RT impor dipakai KK manual, surat, aduan)
				httpx.Err(w, r, 409, "import_blocked_used")
				return
			}
			httpx.Err(w, r, 500, "internal_error")
			return
		}
	}
	if _, err := tx.Exec(ctx, "UPDATE impor_batch SET status='dibatalkan', dibatalkan_oleh=$2, dibatalkan_at=now() WHERE id=$1", id, auth.From(ctx).UserID); err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	if err := app.Audit(ctx, tx, "impor_batal", "impor", strconv.FormatInt(id, 10), map[string]any{
		"nama_file": nama, "penduduk": len(niks), "keluarga": nKK, "wilayah": nWil, "nik": niks,
	}); err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	if err := tx.Commit(ctx); err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func isFK(err error) bool {
	var pe *pgconn.PgError
	return errors.As(err, &pe) && pe.Code == "23503"
}
