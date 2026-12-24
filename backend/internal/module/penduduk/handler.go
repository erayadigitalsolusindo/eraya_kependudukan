package penduduk

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/erakependudukan/backend/internal/app"
	"github.com/erakependudukan/backend/internal/auth"
	"github.com/erakependudukan/backend/internal/crypt"
	"github.com/erakependudukan/backend/internal/domain"
	"github.com/erakependudukan/backend/internal/httpx"
	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/bcrypt"
)

// Referensi mengembalikan daftar kode valid per kelompok (label ada di klien).
func (h *Handler) Referensi(w http.ResponseWriter, r *http.Request) {
	out := make(map[string][]int, len(domain.Referensi))
	for g := range domain.Referensi {
		out[g] = domain.RefCodes(g)
	}
	httpx.JSON(w, 200, out)
}

// List: daftar penduduk dengan filter cari, status (default hidup; "semua" = tanpa filter), jenis kelamin, belum-berkeluarga.
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	page, _ := strconv.Atoi(q.Get("page"))
	if page < 1 {
		page = 1
	}
	const size = 20

	args := []any{"%" + q.Get("cari") + "%"}
	where := []string{"(p.nama ILIKE $1 OR p.nik LIKE $1)"}
	add := func(cond string, v any) {
		args = append(args, v)
		where = append(where, strings.ReplaceAll(cond, "?", "$"+strconv.Itoa(len(args))))
	}
	switch s := q.Get("status"); s {
	case "", "hidup":
		where = append(where, "p.status_dasar='hidup'")
	case "semua":
	case "mati", "pindah", "hilang", "pergi", "tidak_valid":
		add("p.status_dasar=?::status_dasar", s)
	default:
		httpx.Err(w, r, 400, "bad_request")
		return
	}
	if jk := q.Get("jk"); jk == "L" || jk == "P" {
		add("p.jenis_kelamin=?::jenis_kelamin", jk)
	}
	if q.Get("lepas") == "1" {
		where = append(where, "p.keluarga_id IS NULL")
	}
	cond := strings.Join(where, " AND ")

	var total int
	if err := h.DB.QueryRow(r.Context(), "SELECT count(*) FROM penduduk p WHERE "+cond, args...).Scan(&total); err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	n := len(args)
	args = append(args, size, (page-1)*size)
	rows, err := h.DB.Query(r.Context(), fmt.Sprintf(`SELECT p.id, p.nik, p.nama, p.jenis_kelamin::text, p.tanggal_lahir::text, coalesce(p.alamat,''),
		p.status_dasar::text, coalesce(k.no_kk,'')
		FROM penduduk p LEFT JOIN keluarga k ON k.id=p.keluarga_id WHERE %s ORDER BY p.nama, p.id LIMIT $%d OFFSET $%d`, cond, n+1, n+2), args...)
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	defer rows.Close()
	data := []map[string]any{}
	for rows.Next() {
		var id int64
		var nik, nama, jk, tgl, alamat, sd, noKK string
		if err := rows.Scan(&id, &nik, &nama, &jk, &tgl, &alamat, &sd, &noKK); err != nil {
			httpx.Err(w, r, 500, "internal_error")
			return
		}
		data = append(data, map[string]any{"id": id, "nik": nik, "nama": nama, "jenis_kelamin": jk, "tanggal_lahir": tgl,
			"alamat": alamat, "status_dasar": sd, "no_kk": noKK})
	}
	httpx.JSON(w, 200, map[string]any{"data": data, "total": total, "page": page, "size": size})
}

// Get: seluruh isian penduduk + status, keluarga, dan jalur wilayah.
func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	id, ok := app.IDParam(r, "id")
	if !ok {
		httpx.Err(w, r, 400, "invalid_id")
		return
	}
	var raw []byte
	err := h.DB.QueryRow(r.Context(), `SELECT (to_jsonb(p) || coalesce(to_jsonb(d), '{}'::jsonb)) - 'created_by' - 'penduduk_id'
		FROM penduduk p LEFT JOIN penduduk_detail d ON d.penduduk_id=p.id WHERE p.id=$1`, id).Scan(&raw)
	if errors.Is(err, pgx.ErrNoRows) {
		httpx.Err(w, r, 404, "penduduk_not_found")
		return
	}
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	var out map[string]any
	if err := json.Unmarshal(raw, &out); err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	out["ada_password"] = out["password_hash"] != nil
	delete(out, "password_hash")
	delete(out, "password_updated_at")
	delete(out, "nik_ayah_idx")
	delete(out, "nik_ibu_idx")
	nik, _ := out["nik"].(string)
	for _, c := range crypt.Sensitive {
		if v, ok := out[c].(string); ok {
			out[c] = crypt.DecryptField(nik, v)
		}
	}
	var noKK, path *string
	h.DB.QueryRow(r.Context(), "SELECT k.no_kk FROM penduduk p JOIN keluarga k ON k.id=p.keluarga_id WHERE p.id=$1", id).Scan(&noKK)
	h.DB.QueryRow(r.Context(), `WITH RECURSIVE a AS (
			SELECT w.id, w.parent_id, w.nama, w.level FROM wilayah w JOIN penduduk p ON p.wilayah_id=w.id WHERE p.id=$1
			UNION ALL SELECT w.id, w.parent_id, w.nama, w.level FROM wilayah w JOIN a ON w.id=a.parent_id)
		SELECT string_agg(nama, ' / ' ORDER BY level) FROM a`, id).Scan(&path)
	var ktpDepan, ktpBelakang bool
	h.DB.QueryRow(r.Context(), "SELECT EXISTS(SELECT 1 FROM penduduk_ktp WHERE penduduk_id=$1 AND sisi='depan'), EXISTS(SELECT 1 FROM penduduk_ktp WHERE penduduk_id=$1 AND sisi='belakang')", id).Scan(&ktpDepan, &ktpBelakang)
	out["ada_ktp_depan"], out["ada_ktp_belakang"] = ktpDepan, ktpBelakang
	var hasFoto bool
	h.DB.QueryRow(r.Context(), "SELECT EXISTS(SELECT 1 FROM penduduk_foto WHERE penduduk_id=$1)", id).Scan(&hasFoto)
	out["no_kk"], out["wilayah"], out["ada_foto"] = noKK, path, hasFoto
	httpx.JSON(w, 200, out)
}

func decode(w http.ResponseWriter, r *http.Request) (map[string]any, bool) {
	var in map[string]any
	if httpx.Decode(r, &in) != nil || in == nil {
		httpx.Err(w, r, 400, "bad_request")
		return nil, false
	}
	return in, true
}

func invalid(w http.ResponseWriter, r *http.Request, err error) {
	var fe fieldError
	if errors.As(err, &fe) {
		httpx.ErrP(w, r, 422, "validation_failed", map[string]string{"field": fe.Field})
		return
	}
	httpx.Err(w, r, 422, "bad_request")
}

// wilayahOK memastikan wilayah_id (bila diisi) adalah RT.
func (h *Handler) wilayahOK(r *http.Request, in map[string]any) (any, bool) {
	n, ok := in["wilayah_id"].(float64)
	if !ok || n == 0 {
		return nil, true
	}
	var lvl int
	if h.DB.QueryRow(r.Context(), "SELECT level FROM wilayah WHERE id=$1", int(n)).Scan(&lvl) != nil || lvl != 3 {
		return nil, false
	}
	return int(n), true
}

// kataSandi memvalidasi isian opsional "kata_sandi" (8-72 byte, batas bcrypt) dan mengembalikan hash-nya.
// Kosong = tidak diubah (hash == "").
func kataSandi(in map[string]any) (hash string, err error) {
	s, _ := in["kata_sandi"].(string)
	if s == "" {
		return "", nil
	}
	if len(s) < 8 || len(s) > 72 {
		return "", fieldError{"kata_sandi"}
	}
	b, err := bcrypt.GenerateFromPassword([]byte(s), bcrypt.DefaultCost)
	return string(b), err
}

func setKataSandi(r *http.Request, tx pgx.Tx, id int64, hash string) error {
	if hash == "" {
		return nil
	}
	_, err := tx.Exec(r.Context(), "UPDATE penduduk_detail SET password_hash=$2, password_updated_at=now() WHERE penduduk_id=$1", id, hash)
	return err
}

// Create: data awal (migrasi data eksisting) tanpa log peristiwa. Kelahiran/pindah masuk lewat /mutasi/masuk.
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	in, ok := decode(w, r)
	if !ok {
		return
	}
	usulan, err := h.resolvePekerjaan(r, in)
	var b built
	if err == nil {
		b, err = build(in)
	}
	var pwHash string
	if err == nil {
		pwHash, err = kataSandi(in)
	}
	if err != nil {
		invalid(w, r, err)
		return
	}
	wid, ok := h.wilayahOK(r, in)
	if !ok {
		httpx.Err(w, r, 422, "pick_rt")
		return
	}
	if err = b.encryptDetail(); err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	cols := append(b.coreCols, "wilayah_id", "created_by")
	vals := append(b.coreVals, wid, auth.From(r.Context()).UserID)
	ph := make([]string, len(cols))
	for i := range ph {
		ph[i] = "$" + strconv.Itoa(i+1)
	}
	tx, err := h.DB.Begin(r.Context())
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	defer tx.Rollback(r.Context())
	var id int64
	err = tx.QueryRow(r.Context(), fmt.Sprintf("INSERT INTO penduduk(%s) VALUES(%s) RETURNING id", strings.Join(cols, ","), strings.Join(ph, ",")), vals...).Scan(&id)
	if app.IsUnique(err) {
		httpx.Err(w, r, 409, "nik_taken")
		return
	}
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	if err = upsertDetail(r, tx, id, b); err == nil {
		err = setKataSandi(r, tx, id, pwHash)
	}
	if err == nil {
		err = ajukanPekerjaan(r, tx, usulan)
	}
	if err == nil {
		err = app.Audit(r.Context(), tx, "create", "penduduk", strconv.FormatInt(id, 10), map[string]any{"nik": b.nik()})
	}
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	if err = tx.Commit(r.Context()); err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	httpx.JSON(w, 201, map[string]any{"id": id})
}

// upsertDetail menulis penduduk_detail (satu baris per penduduk).
func upsertDetail(r *http.Request, tx pgx.Tx, id int64, b built) error {
	ph := make([]string, len(b.detCols))
	set := make([]string, len(b.detCols))
	for i, c := range b.detCols {
		ph[i] = "$" + strconv.Itoa(i+2)
		set[i] = c + "=EXCLUDED." + c
	}
	_, err := tx.Exec(r.Context(), fmt.Sprintf("INSERT INTO penduduk_detail(penduduk_id,%s) VALUES($1,%s) ON CONFLICT (penduduk_id) DO UPDATE SET %s",
		strings.Join(b.detCols, ","), strings.Join(ph, ","), strings.Join(set, ",")), append([]any{id}, b.detVals...)...)
	return err
}

// Update mengganti seluruh isian yang diatur `fields`. Status dasar & keluarga tidak diubah di sini
// (gunakan /mutasi dan /keluarga). Data lama disimpan ke audit_log.
func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	id, ok := app.IDParam(r, "id")
	if !ok {
		httpx.Err(w, r, 400, "invalid_id")
		return
	}
	in, ok := decode(w, r)
	if !ok {
		return
	}
	usulan, err := h.resolvePekerjaan(r, in)
	var b built
	if err == nil {
		b, err = build(in)
	}
	var pwHash string
	if err == nil {
		pwHash, err = kataSandi(in)
	}
	if err != nil {
		invalid(w, r, err)
		return
	}
	wid, ok := h.wilayahOK(r, in)
	if !ok {
		httpx.Err(w, r, 422, "pick_rt")
		return
	}
	if err = b.encryptDetail(); err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	cols, vals := b.coreCols, b.coreVals
	tx, err := h.DB.Begin(r.Context())
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	defer tx.Rollback(r.Context())

	var old []byte
	var kel *int64
	if err = tx.QueryRow(r.Context(), `SELECT to_jsonb(p) || coalesce(to_jsonb(d), '{}'::jsonb), p.keluarga_id
		FROM penduduk p LEFT JOIN penduduk_detail d ON d.penduduk_id=p.id WHERE p.id=$1 FOR UPDATE OF p`, id).Scan(&old, &kel); err != nil {
		httpx.Err(w, r, 404, "penduduk_not_found")
		return
	}
	if kel == nil { // wilayah hanya bisa diubah bila belum berkeluarga (mengikuti KK)
		cols = append(cols, "wilayah_id")
		vals = append(vals, wid)
	}
	set := make([]string, len(cols))
	for i, c := range cols {
		set[i] = fmt.Sprintf("%s=$%d", c, i+1)
	}
	vals = append(vals, id)
	if _, err = tx.Exec(r.Context(), fmt.Sprintf("UPDATE penduduk SET %s, updated_at=now() WHERE id=$%d", strings.Join(set, ","), len(vals)), vals...); err != nil {
		if app.IsUnique(err) {
			httpx.Err(w, r, 409, "nik_taken")
			return
		}
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	if err = upsertDetail(r, tx, id, b); err == nil {
		err = setKataSandi(r, tx, id, pwHash)
	}
	if err == nil {
		err = ajukanPekerjaan(r, tx, usulan)
	}
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	var cur []byte
	if err = tx.QueryRow(r.Context(), `SELECT to_jsonb(p) || coalesce(to_jsonb(d), '{}'::jsonb)
		FROM penduduk p LEFT JOIN penduduk_detail d ON d.penduduk_id=p.id WHERE p.id=$1`, id).Scan(&cur); err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	var oldRow, curRow map[string]any
	json.Unmarshal(old, &oldRow)
	json.Unmarshal(cur, &curRow)
	if oldNIK, _ := oldRow["nik"].(string); oldNIK != "" && oldNIK != b.nik() {
		if err = rekeyKTP(r, tx, id, oldNIK, b.nik()); err != nil { // kunci diturunkan dari NIK: berkas KTP ikut dienkripsi ulang
			httpx.Err(w, r, 500, "internal_error")
			return
		}
		var anak []int64
		if anak, err = ikutiNIKOrangTua(r.Context(), tx, oldNIK, b.nik()); err != nil { // anak: nik_ayah/nik_ibu ikut berubah
			httpx.Err(w, r, 500, "internal_error")
			return
		}
		for _, aid := range anak { // nilai terenkripsi dicatat "***"; catatan menunjuk penyebabnya
			if err = app.Audit(r.Context(), tx, "update", "penduduk", strconv.FormatInt(aid, 10), map[string]any{"lama": map[string]any{"nik_orang_tua": "***"}, "baru": map[string]any{"nik_orang_tua": "***", "karena_penduduk_id": id}}); err != nil {
				httpx.Err(w, r, 500, "internal_error")
				return
			}
		}
	}
	// Hanya kolom yang berubah (lama/baru). Hash kata sandi diabaikan; kolom sensitif (terenkripsi) dicatat sebagai "***".
	mask := map[string]bool{}
	for k := range curRow {
		if crypt.IsSensitive(k) {
			mask[k] = true
		}
	}
	for k := range oldRow {
		if crypt.IsSensitive(k) {
			mask[k] = true
		}
	}
	if pwHash != "" {
		mask["password_updated_at"] = true
	}
	lama, baru := app.Diff(oldRow, curRow, map[string]bool{"password_hash": true, "updated_at": true, "nik_ayah_idx": true, "nik_ibu_idx": true, "password_updated_at": pwHash == ""}, mask)
	if len(lama) > 0 {
		if err = app.Audit(r.Context(), tx, "update", "penduduk", strconv.FormatInt(id, 10), map[string]any{"lama": lama, "baru": baru}); err != nil {
			httpx.Err(w, r, 500, "internal_error")
			return
		}
	}
	if err = tx.Commit(r.Context()); err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
