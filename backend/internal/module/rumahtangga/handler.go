package rumahtangga

import (
	"net/http"
	"strconv"

	"github.com/erakependudukan/backend/internal/app"
	"github.com/erakependudukan/backend/internal/httpx"
	"github.com/jackc/pgx/v5"
)

// wilayahPath menyusun teks "Dusun / RW / RT" dari alias tabel wilayah level RT.
func wilayahPath(alias string) string {
	return `(SELECT string_agg(x.nama, ' / ' ORDER BY x.level) FROM wilayah x
		WHERE x.id=` + alias + `.id OR x.id=` + alias + `.parent_id
		OR x.id=(SELECT parent_id FROM wilayah y WHERE y.id=` + alias + `.parent_id))`
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	page, _ := strconv.Atoi(q.Get("page"))
	if page < 1 {
		page = 1
	}
	const size = 20
	cari := "%" + q.Get("cari") + "%"
	const from = `FROM rumah_tangga rt
		JOIN wilayah w ON w.id=rt.wilayah_id
		WHERE (coalesce(rt.no_rumah,'') ILIKE $1 OR coalesce(rt.nama,'') ILIKE $1 OR coalesce(rt.alamat,'') ILIKE $1
			OR EXISTS (SELECT 1 FROM penduduk p WHERE p.rumah_tangga_id=rt.id AND (p.nama ILIKE $1 OR p.nik LIKE $1)))`
	var total int
	h.DB.QueryRow(r.Context(), "SELECT count(*) "+from, cari).Scan(&total)
	rows, err := h.DB.Query(r.Context(), `SELECT rt.id, coalesce(rt.no_rumah,''), coalesce(rt.nama,''), coalesce(rt.alamat,''), rt.wilayah_id, `+wilayahPath("w")+`,
		(SELECT count(*) FROM penduduk p WHERE p.rumah_tangga_id=rt.id AND p.status_dasar='hidup'),
		(SELECT count(*) FROM rumah_tangga_foto f WHERE f.rumah_tangga_id=rt.id),
		coalesce((SELECT string_agg(n.nama, ', ') FROM (SELECT p.nama FROM penduduk p WHERE p.rumah_tangga_id=rt.id AND p.status_dasar='hidup'
			ORDER BY coalesce(p.hubungan_keluarga,99), p.tanggal_lahir LIMIT 4) n),'')
		`+from+` ORDER BY w.id, rt.no_rumah, rt.id LIMIT $2 OFFSET $3`, cari, size, (page-1)*size)
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	defer rows.Close()
	data := []map[string]any{}
	for rows.Next() {
		var id int64
		var wid, jml, foto int
		var no, nama, alamat, path, penghuni string
		if err := rows.Scan(&id, &no, &nama, &alamat, &wid, &path, &jml, &foto, &penghuni); err != nil {
			httpx.Err(w, r, 500, "internal_error")
			return
		}
		data = append(data, map[string]any{"id": id, "no_rumah": no, "nama": nama, "alamat": alamat, "wilayah_id": wid, "wilayah": path,
			"jumlah_penghuni": jml, "jumlah_foto": foto, "penghuni": penghuni})
	}
	// Indikator desa (tidak terpengaruh pencarian).
	var rumah, penghuni, tanpa int
	h.DB.QueryRow(r.Context(), `SELECT (SELECT count(*) FROM rumah_tangga),
		(SELECT count(*) FROM penduduk WHERE rumah_tangga_id IS NOT NULL AND status_dasar='hidup'),
		(SELECT count(*) FROM penduduk WHERE rumah_tangga_id IS NULL AND status_dasar='hidup')`).Scan(&rumah, &penghuni, &tanpa)
	httpx.JSON(w, 200, map[string]any{"data": data, "total": total, "page": page, "size": size,
		"ringkasan": map[string]any{"jumlah_rumah": rumah, "jumlah_penghuni": penghuni, "penduduk_tanpa_rumah": tanpa}})
}

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	id, ok := app.IDParam(r, "id")
	if !ok {
		httpx.Err(w, r, 400, "invalid_id")
		return
	}
	var (
		no, nama, alamat, patokan, path string
		wid                             int
		lat, lng                        *float64
	)
	err := h.DB.QueryRow(r.Context(), `SELECT coalesce(rt.no_rumah,''), coalesce(rt.nama,''), coalesce(rt.alamat,''), coalesce(rt.patokan,''),
		rt.wilayah_id, `+wilayahPath("w")+`, rt.latitude, rt.longitude
		FROM rumah_tangga rt JOIN wilayah w ON w.id=rt.wilayah_id WHERE rt.id=$1`, id).Scan(&no, &nama, &alamat, &patokan, &wid, &path, &lat, &lng)
	if err == pgx.ErrNoRows {
		httpx.Err(w, r, 404, "rumah_not_found")
		return
	}
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	rows, err := h.DB.Query(r.Context(), `SELECT p.id, p.nik, p.nama, p.jenis_kelamin::text, p.tanggal_lahir::text, coalesce(p.hubungan_keluarga,0),
		coalesce(k.no_kk,''), p.keluarga_id
		FROM penduduk p LEFT JOIN keluarga k ON k.id=p.keluarga_id
		WHERE p.rumah_tangga_id=$1 AND p.status_dasar='hidup' ORDER BY k.no_kk, coalesce(p.hubungan_keluarga,99), p.tanggal_lahir`, id)
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	defer rows.Close()
	penghuni := []map[string]any{}
	for rows.Next() {
		var pid int64
		var kid *int64
		var shdk int
		var nik, nm, jk, tgl, noKK string
		if err := rows.Scan(&pid, &nik, &nm, &jk, &tgl, &shdk, &noKK, &kid); err != nil {
			httpx.Err(w, r, 500, "internal_error")
			return
		}
		penghuni = append(penghuni, map[string]any{"id": pid, "nik": nik, "nama": nm, "jenis_kelamin": jk, "tanggal_lahir": tgl,
			"hubungan_keluarga": shdk, "no_kk": noKK, "keluarga_id": kid})
	}
	rows.Close()
	fotos := []map[string]any{}
	if fr, err := h.DB.Query(r.Context(), "SELECT id FROM rumah_tangga_foto WHERE rumah_tangga_id=$1 ORDER BY id", id); err == nil {
		defer fr.Close()
		for fr.Next() {
			var fid int64
			if fr.Scan(&fid) == nil {
				fotos = append(fotos, map[string]any{"id": fid})
			}
		}
	}
	httpx.JSON(w, 200, map[string]any{"id": id, "no_rumah": no, "nama": nama, "alamat": alamat, "patokan": patokan,
		"wilayah_id": wid, "wilayah": path, "latitude": lat, "longitude": lng, "penghuni": penghuni, "foto": fotos})
}

type rumahIn struct {
	NoRumah   string   `json:"no_rumah"`
	Nama      string   `json:"nama"`
	WilayahID int      `json:"wilayah_id"`
	Alamat    string   `json:"alamat"`
	Patokan   string   `json:"patokan"`
	Latitude  *float64 `json:"latitude"`
	Longitude *float64 `json:"longitude"`
}

func (in *rumahIn) valid() bool {
	if (in.Latitude == nil) != (in.Longitude == nil) {
		return false
	}
	if in.Latitude != nil && (*in.Latitude < -90 || *in.Latitude > 90 || *in.Longitude < -180 || *in.Longitude > 180) {
		return false
	}
	return true
}

// cekRT memastikan wilayah_id adalah RT (level 3).
func (h *Handler) cekRT(r *http.Request, id int) bool {
	var lvl int
	return h.DB.QueryRow(r.Context(), "SELECT level FROM wilayah WHERE id=$1", id).Scan(&lvl) == nil && lvl == 3
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var in rumahIn
	if httpx.Decode(r, &in) != nil || !in.valid() {
		httpx.Err(w, r, 422, "rumah_input_invalid")
		return
	}
	if !h.cekRT(r, in.WilayahID) {
		httpx.Err(w, r, 422, "pick_rt")
		return
	}
	var id int64
	err := h.DB.QueryRow(r.Context(), `INSERT INTO rumah_tangga(no_rumah,nama,wilayah_id,alamat,patokan,latitude,longitude)
		VALUES(nullif($1,''),nullif($2,''),$3,nullif($4,''),nullif($5,''),$6,$7) RETURNING id`,
		in.NoRumah, in.Nama, in.WilayahID, in.Alamat, in.Patokan, in.Latitude, in.Longitude).Scan(&id)
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	httpx.JSON(w, 201, map[string]any{"id": id})
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	id, ok := app.IDParam(r, "id")
	var in rumahIn
	if !ok || httpx.Decode(r, &in) != nil || !in.valid() {
		httpx.Err(w, r, 422, "rumah_input_invalid")
		return
	}
	if !h.cekRT(r, in.WilayahID) {
		httpx.Err(w, r, 422, "pick_rt")
		return
	}
	tag, err := h.DB.Exec(r.Context(), `UPDATE rumah_tangga SET no_rumah=nullif($1,''), nama=nullif($2,''), wilayah_id=$3, alamat=nullif($4,''),
		patokan=nullif($5,''), latitude=$6, longitude=$7, updated_at=now() WHERE id=$8`,
		in.NoRumah, in.Nama, in.WilayahID, in.Alamat, in.Patokan, in.Latitude, in.Longitude, id)
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	if tag.RowsAffected() == 0 {
		httpx.Err(w, r, 404, "rumah_not_found")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	id, ok := app.IDParam(r, "id")
	if !ok {
		httpx.Err(w, r, 400, "invalid_id")
		return
	}
	tx, err := h.DB.Begin(r.Context())
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	defer tx.Rollback(r.Context())
	if _, err = tx.Exec(r.Context(), "UPDATE penduduk SET rumah_tangga_id=NULL, updated_at=now() WHERE rumah_tangga_id=$1", id); err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	tag, err := tx.Exec(r.Context(), "DELETE FROM rumah_tangga WHERE id=$1", id)
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	if tag.RowsAffected() == 0 {
		httpx.Err(w, r, 404, "rumah_not_found")
		return
	}
	if err = tx.Commit(r.Context()); err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

type penghuniIn struct {
	PendudukID int64 `json:"penduduk_id"`
	KeluargaID int64 `json:"keluarga_id"` // menambahkan seluruh anggota hidup sebuah KK sekaligus
}

// PenghuniAdd menautkan penduduk (atau seluruh anggota sebuah KK) ke rumah ini.
func (h *Handler) PenghuniAdd(w http.ResponseWriter, r *http.Request) {
	rid, ok := app.IDParam(r, "id")
	var in penghuniIn
	if !ok || httpx.Decode(r, &in) != nil || (in.PendudukID == 0) == (in.KeluargaID == 0) {
		httpx.Err(w, r, 422, "penghuni_required")
		return
	}
	tx, err := h.DB.Begin(r.Context())
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	defer tx.Rollback(r.Context())
	var one int
	if tx.QueryRow(r.Context(), "SELECT 1 FROM rumah_tangga WHERE id=$1 FOR UPDATE", rid).Scan(&one) != nil {
		httpx.Err(w, r, 404, "rumah_not_found")
		return
	}
	cond, arg := "id=$2", in.PendudukID
	if in.KeluargaID != 0 {
		cond, arg = "keluarga_id=$2", in.KeluargaID
	}
	var lain int
	tx.QueryRow(r.Context(), "SELECT count(*) FROM penduduk WHERE "+cond+" AND status_dasar='hidup' AND rumah_tangga_id IS NOT NULL AND rumah_tangga_id<>$1", rid, arg).Scan(&lain)
	if lain > 0 {
		httpx.Err(w, r, 409, "penduduk_in_rumah")
		return
	}
	tag, err := tx.Exec(r.Context(), "UPDATE penduduk SET rumah_tangga_id=$1, updated_at=now() WHERE "+cond+" AND status_dasar='hidup'", rid, arg)
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	if tag.RowsAffected() == 0 {
		httpx.Err(w, r, 422, "penduduk_not_alive")
		return
	}
	if err = tx.Commit(r.Context()); err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) PenghuniRemove(w http.ResponseWriter, r *http.Request) {
	rid, ok1 := app.IDParam(r, "id")
	pid, ok2 := app.IDParam(r, "pid")
	if !ok1 || !ok2 {
		httpx.Err(w, r, 400, "invalid_id")
		return
	}
	tag, err := h.DB.Exec(r.Context(), "UPDATE penduduk SET rumah_tangga_id=NULL, updated_at=now() WHERE id=$1 AND rumah_tangga_id=$2", pid, rid)
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	if tag.RowsAffected() == 0 {
		httpx.Err(w, r, 404, "penghuni_not_found")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
