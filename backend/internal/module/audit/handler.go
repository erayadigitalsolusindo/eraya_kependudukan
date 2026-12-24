package audit

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/erakependudukan/backend/internal/app"
	"github.com/erakependudukan/backend/internal/httpx"
)

func tgl(s string) any {
	if _, err := time.Parse("2006-01-02", s); err != nil {
		return nil
	}
	return s
}

// List: audit_log desa aktif dengan filter entitas, aksi, pengguna, rentang tanggal; terbaru dulu.
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	page, _ := strconv.Atoi(q.Get("page"))
	if page < 1 {
		page = 1
	}
	const size = 25
	uid, _ := strconv.ParseInt(q.Get("user"), 10, 64)
	const from = `FROM audit_log a LEFT JOIN users u ON u.id=a.user_id
		WHERE ($1='' OR a.entitas=$1) AND ($2='' OR a.aksi=$2) AND ($3=0 OR a.user_id=$3)
		AND ($4::date IS NULL OR a.created_at>=$4::date) AND ($5::date IS NULL OR a.created_at<$5::date+1)
		AND ($6='' OR a.entitas_id=$6)`
	args := []any{q.Get("entitas"), q.Get("aksi"), uid, tgl(q.Get("dari")), tgl(q.Get("sampai")), q.Get("entitas_id")}
	var total int
	h.DB.QueryRow(r.Context(), "SELECT count(*) "+from, args...).Scan(&total)
	rows, err := h.DB.Query(r.Context(), `SELECT a.id, a.created_at, coalesce(a.user_id,0), coalesce(u.nama,''), a.aksi, a.entitas, coalesce(a.entitas_id,''),
		CASE WHEN a.entitas='penduduk' AND a.entitas_id ~ '^[0-9]+$' THEN (SELECT nama FROM penduduk WHERE id=a.entitas_id::bigint)
		     WHEN a.entitas='keluarga' AND a.entitas_id ~ '^[0-9]+$' THEN (SELECT no_kk FROM keluarga WHERE id=a.entitas_id::bigint)
		     WHEN a.entitas='impor' AND a.entitas_id ~ '^[0-9]+$' THEN (SELECT nama_file FROM impor_batch WHERE id=a.entitas_id::bigint)
			     WHEN a.entitas='bantuan_program' AND a.entitas_id ~ '^[0-9]+$' THEN (SELECT nama FROM bantuan_program WHERE id=a.entitas_id::bigint)
			     WHEN a.entitas='bantuan_penerima' AND a.entitas_id ~ '^[0-9]+$' THEN (SELECT bp.nama || ' — ' || coalesce(pd.nama, kk.no_kk::text)
			          FROM bantuan_penerima bn JOIN bantuan_program bp ON bp.id=bn.program_id LEFT JOIN penduduk pd ON pd.id=bn.penduduk_id
			          LEFT JOIN keluarga kk ON kk.id=bn.keluarga_id WHERE bn.id=a.entitas_id::bigint) END,
		a.data `+from+` ORDER BY a.created_at DESC, a.id DESC LIMIT $7 OFFSET $8`, append(args, size, (page-1)*size)...)
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	defer rows.Close()
	data := []map[string]any{}
	for rows.Next() {
		var id, uidv int64
		var at time.Time
		var user, aksi, ent, eid string
		var label *string
		var d json.RawMessage
		if err := rows.Scan(&id, &at, &uidv, &user, &aksi, &ent, &eid, &label, &d); err != nil {
			httpx.Err(w, r, 500, "internal_error")
			return
		}
		data = append(data, map[string]any{"id": id, "waktu": at, "user_id": uidv, "user": user, "aksi": aksi,
			"entitas": ent, "entitas_id": eid, "label": label, "data": d})
	}
	httpx.JSON(w, 200, map[string]any{"data": data, "total": total, "page": page, "size": size})
}

type item struct {
	Sumber string          `json:"sumber"` // peristiwa | keluarga | audit
	Waktu  time.Time       `json:"waktu"`
	Kode   int             `json:"kode,omitempty"`
	Aksi   string          `json:"aksi,omitempty"`
	User   string          `json:"user"`
	Tgl    string          `json:"tgl_peristiwa,omitempty"`
	KelID  *int64          `json:"keluarga_id,omitempty"`
	PendID *int64          `json:"penduduk_id,omitempty"`
	Detail json.RawMessage `json:"detail"`
}

// RiwayatPenduduk: peristiwa penduduk + peristiwa keluarga yang menyangkut orang ini + perubahan datanya.
func (h *Handler) RiwayatPenduduk(w http.ResponseWriter, r *http.Request) {
	id, ok := app.IDParam(r, "id")
	if !ok {
		httpx.Err(w, r, 400, "invalid_id")
		return
	}
	h.riwayat(w, r, `
		SELECT 'peristiwa', l.created_at, l.kode_peristiwa, '', coalesce(u.nama,''), l.tgl_peristiwa::text, NULL::bigint, l.penduduk_id,
		       l.detail || jsonb_build_object('no_kk', l.no_kk, 'catatan', l.catatan)
		  FROM log_penduduk l LEFT JOIN users u ON u.id=l.created_by WHERE l.penduduk_id=$1
		UNION ALL
		SELECT 'keluarga', l.created_at, l.kode_peristiwa, '', coalesce(u.nama,''), l.tgl_peristiwa::text, l.keluarga_id, l.penduduk_id,
		       l.detail || jsonb_build_object('no_kk', (SELECT no_kk FROM keluarga WHERE id=l.keluarga_id))
		  FROM log_keluarga l LEFT JOIN users u ON u.id=l.created_by WHERE l.penduduk_id=$1
		UNION ALL
		SELECT 'audit', a.created_at, 0, a.aksi, coalesce(u.nama,''), '', NULL::bigint, $1::bigint, coalesce(a.data, '{}'::jsonb)
		  FROM audit_log a LEFT JOIN users u ON u.id=a.user_id WHERE a.entitas='penduduk' AND a.entitas_id=$1::text
		UNION ALL
		SELECT 'audit', b.created_at, 0, 'impor', coalesce(u.nama,''), '', NULL::bigint, $1::bigint,
		       jsonb_build_object('nama_file', b.nama_file, 'impor', b.id)
		  FROM penduduk p JOIN impor_batch b ON b.id=p.impor_id LEFT JOIN users u ON u.id=b.created_by WHERE p.id=$1
		ORDER BY 2 DESC LIMIT 200`, id)
}

// RiwayatKeluarga: peristiwa keluarga + perubahan data KK (termasuk nama anggota yang terlibat).
func (h *Handler) RiwayatKeluarga(w http.ResponseWriter, r *http.Request) {
	id, ok := app.IDParam(r, "id")
	if !ok {
		httpx.Err(w, r, 400, "invalid_id")
		return
	}
	h.riwayat(w, r, `
		SELECT 'keluarga', l.created_at, l.kode_peristiwa, '', coalesce(u.nama,''), l.tgl_peristiwa::text, l.keluarga_id, l.penduduk_id,
		       l.detail || jsonb_build_object('nama', (SELECT nama FROM penduduk WHERE id=l.penduduk_id))
		  FROM log_keluarga l LEFT JOIN users u ON u.id=l.created_by WHERE l.keluarga_id=$1
		UNION ALL
		SELECT 'audit', a.created_at, 0, a.aksi, coalesce(u.nama,''), '', $1::bigint, NULL::bigint, coalesce(a.data, '{}'::jsonb)
		  FROM audit_log a LEFT JOIN users u ON u.id=a.user_id WHERE a.entitas='keluarga' AND a.entitas_id=$1::text
		ORDER BY 2 DESC LIMIT 200`, id)
}

func (h *Handler) riwayat(w http.ResponseWriter, r *http.Request, sql string, id int64) {
	rows, err := h.DB.Query(r.Context(), sql, id)
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	defer rows.Close()
	out := []item{}
	for rows.Next() {
		var it item
		if err := rows.Scan(&it.Sumber, &it.Waktu, &it.Kode, &it.Aksi, &it.User, &it.Tgl, &it.KelID, &it.PendID, &it.Detail); err != nil {
			httpx.Err(w, r, 500, "internal_error")
			return
		}
		out = append(out, it)
	}
	httpx.JSON(w, 200, map[string]any{"data": out})
}
