package bantuan

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/erakependudukan/backend/internal/app"
	"github.com/erakependudukan/backend/internal/auth"
	"github.com/erakependudukan/backend/internal/httpx"
	"github.com/erakependudukan/backend/internal/tenant"
	"github.com/jackc/pgx/v5"
)

var (
	sumbers  = map[string]bool{"pusat": true, "provinsi": true, "kabupaten": true, "desa": true, "swasta": true, "lainnya": true}
	jeniss   = map[string]bool{"uang": true, "barang": true, "jasa": true}
	sasarans = map[string]bool{"penduduk": true, "keluarga": true}
	statuses = map[string]bool{"terdaftar": true, "diterima": true, "batal": true}
)

const maxNilai = 100_000_000_000

func itoa(n int64) string { return strconv.FormatInt(n, 10) }

func bad(w http.ResponseWriter, r *http.Request, field string) {
	httpx.ErrP(w, r, 422, "validation_failed", map[string]string{"field": field})
}

func teks(s string, min, max int) (string, bool) {
	s = strings.Join(strings.Fields(s), " ")
	n := utf8.RuneCountInString(s)
	return s, n >= min && n <= max
}

func tgl(s string) (time.Time, bool) {
	t, err := time.Parse("2006-01-02", s)
	return t, err == nil
}

// ---------------------------------------------------------------- program

const programCols = `p.id, p.nama, p.sumber, p.jenis, p.sasaran, p.nilai, coalesce(p.bentuk,''), coalesce(p.kuota,0), p.mulai::text,
	coalesce(p.selesai::text,''), coalesce(p.keterangan,''), p.aktif,
	(SELECT count(*) FROM bantuan_penerima b WHERE b.program_id=p.id AND b.status<>'batal'),
	(SELECT count(*) FROM bantuan_penerima b WHERE b.program_id=p.id AND b.status='diterima'),
	(SELECT coalesce(sum(b.jumlah),0) FROM bantuan_penerima b WHERE b.program_id=p.id AND b.status='diterima'),
	(SELECT count(*) FROM bantuan_penerima b WHERE b.program_id=p.id AND b.status='batal')`

func scanProgram(row pgx.Row) (map[string]any, error) {
	var id, nilai, tersalur int64
	var kuota, terdaftar, diterima, batal int
	var nama, sumber, jenis, sasaran, bentuk, mulai, selesai, ket string
	var aktif bool
	if err := row.Scan(&id, &nama, &sumber, &jenis, &sasaran, &nilai, &bentuk, &kuota, &mulai, &selesai, &ket, &aktif, &terdaftar, &diterima, &tersalur, &batal); err != nil {
		return nil, err
	}
	return map[string]any{"id": id, "nama": nama, "sumber": sumber, "jenis": jenis, "sasaran": sasaran, "nilai": nilai, "bentuk": bentuk,
		"kuota": kuota, "mulai": mulai, "selesai": selesai, "keterangan": ket, "aktif": aktif, "penerima": terdaftar, "diterima": diterima,
		"tersalur": tersalur, "batal": batal}, nil
}

// List: semua program desa beserta ringkasan (penerima, sudah diterima, total tersalur).
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	rows, err := h.DB.Query(r.Context(), "SELECT "+programCols+" FROM bantuan_program p ORDER BY p.aktif DESC, p.mulai DESC, p.id DESC")
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	defer rows.Close()
	data := []map[string]any{}
	for rows.Next() {
		m, err := scanProgram(rows)
		if err != nil {
			httpx.Err(w, r, 500, "internal_error")
			return
		}
		data = append(data, m)
	}
	httpx.JSON(w, 200, map[string]any{"data": data})
}

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	id, ok := app.IDParam(r, "id")
	if !ok {
		httpx.Err(w, r, 400, "invalid_id")
		return
	}
	m, err := scanProgram(h.DB.QueryRow(r.Context(), "SELECT "+programCols+" FROM bantuan_program p WHERE p.id=$1", id))
	if errors.Is(err, pgx.ErrNoRows) {
		httpx.Err(w, r, 404, "bantuan_not_found")
		return
	}
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	httpx.JSON(w, 200, m)
}

type programIn struct {
	Nama       string `json:"nama"`
	Sumber     string `json:"sumber"`
	Jenis      string `json:"jenis"`
	Sasaran    string `json:"sasaran"`
	Nilai      int64  `json:"nilai"`
	Bentuk     string `json:"bentuk"`
	Kuota      int    `json:"kuota"`
	Mulai      string `json:"mulai"`
	Selesai    string `json:"selesai"`
	Keterangan string `json:"keterangan"`
	Aktif      *bool  `json:"aktif"`
}

func (in *programIn) valid() (string, bool) {
	var ok bool
	if in.Nama, ok = teks(in.Nama, 1, 120); !ok {
		return "nama", false
	}
	if !sumbers[in.Sumber] {
		return "sumber", false
	}
	if !jeniss[in.Jenis] {
		return "jenis", false
	}
	if !sasarans[in.Sasaran] {
		return "sasaran", false
	}
	if in.Nilai < 0 || in.Nilai > maxNilai || (in.Jenis == "uang" && in.Nilai == 0) {
		return "nilai", false
	}
	if in.Bentuk, ok = teks(in.Bentuk, 0, 120); !ok {
		return "bentuk", false
	}
	if in.Kuota < 0 || in.Kuota > 10_000_000 {
		return "kuota", false
	}
	mulai, ok := tgl(in.Mulai)
	if !ok {
		return "mulai", false
	}
	if in.Selesai != "" {
		if s, ok := tgl(in.Selesai); !ok || s.Before(mulai) {
			return "selesai", false
		}
	}
	in.Keterangan = strings.TrimSpace(in.Keterangan)
	if utf8.RuneCountInString(in.Keterangan) > 1000 {
		return "keterangan", false
	}
	return "", true
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var in programIn
	if httpx.Decode(r, &in) != nil {
		httpx.Err(w, r, 400, "bad_request")
		return
	}
	if f, ok := in.valid(); !ok {
		bad(w, r, f)
		return
	}
	tx, err := h.DB.Begin(r.Context())
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	defer tx.Rollback(r.Context())
	var dup int
	tx.QueryRow(r.Context(), "SELECT count(*) FROM bantuan_program WHERE lower(nama)=lower($1)", in.Nama).Scan(&dup)
	if dup > 0 {
		httpx.Err(w, r, 409, "bantuan_name_taken")
		return
	}
	var id int64
	err = tx.QueryRow(r.Context(), `INSERT INTO bantuan_program(nama,sumber,jenis,sasaran,nilai,bentuk,kuota,mulai,selesai,keterangan,dibuat_oleh)
		VALUES($1,$2,$3,$4,$5,nullif($6,''),nullif($7,0),$8,nullif($9,'')::date,nullif($10,''),$11) RETURNING id`,
		in.Nama, in.Sumber, in.Jenis, in.Sasaran, in.Nilai, in.Bentuk, in.Kuota, in.Mulai, in.Selesai, in.Keterangan, auth.From(r.Context()).UserID).Scan(&id)
	if err == nil {
		err = app.Audit(r.Context(), tx, "create", "bantuan_program", itoa(id), map[string]any{"nama": in.Nama, "sumber": in.Sumber, "jenis": in.Jenis,
			"sasaran": in.Sasaran, "nilai": in.Nilai, "kuota": in.Kuota, "mulai": in.Mulai, "selesai": in.Selesai})
	}
	if err == nil {
		err = tx.Commit(r.Context())
	}
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	httpx.JSON(w, 201, map[string]any{"id": id})
}

// Update: ubah data program. Sasaran (penduduk/KK) dikunci begitu ada penerima, dan kuota tidak boleh di bawah jumlah penerima.
func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	id, ok := app.IDParam(r, "id")
	if !ok {
		httpx.Err(w, r, 400, "invalid_id")
		return
	}
	var in programIn
	if httpx.Decode(r, &in) != nil {
		httpx.Err(w, r, 400, "bad_request")
		return
	}
	if f, ok := in.valid(); !ok {
		bad(w, r, f)
		return
	}
	if in.Aktif == nil {
		bad(w, r, "aktif")
		return
	}
	tx, err := h.DB.Begin(r.Context())
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	defer tx.Rollback(r.Context())
	var oldNama, oldSumber, oldJenis, oldSasaran, oldMulai, oldSelesai string
	var oldNilai int64
	var oldKuota int
	var oldAktif bool
	err = tx.QueryRow(r.Context(), `SELECT nama,sumber,jenis,sasaran,nilai,coalesce(kuota,0),mulai::text,coalesce(selesai::text,''),aktif
		FROM bantuan_program WHERE id=$1 FOR UPDATE`, id).Scan(&oldNama, &oldSumber, &oldJenis, &oldSasaran, &oldNilai, &oldKuota, &oldMulai, &oldSelesai, &oldAktif)
	if errors.Is(err, pgx.ErrNoRows) {
		httpx.Err(w, r, 404, "bantuan_not_found")
		return
	}
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	var n int
	tx.QueryRow(r.Context(), "SELECT count(*) FROM bantuan_penerima WHERE program_id=$1 AND status<>'batal'", id).Scan(&n)
	if in.Sasaran != oldSasaran {
		var semua int
		tx.QueryRow(r.Context(), "SELECT count(*) FROM bantuan_penerima WHERE program_id=$1", id).Scan(&semua)
		if semua > 0 {
			httpx.Err(w, r, 409, "bantuan_target_locked")
			return
		}
	}
	if in.Kuota > 0 && in.Kuota < n {
		httpx.Err(w, r, 409, "bantuan_quota_below")
		return
	}
	var dup int
	tx.QueryRow(r.Context(), "SELECT count(*) FROM bantuan_program WHERE lower(nama)=lower($1) AND id<>$2", in.Nama, id).Scan(&dup)
	if dup > 0 {
		httpx.Err(w, r, 409, "bantuan_name_taken")
		return
	}
	if _, err = tx.Exec(r.Context(), `UPDATE bantuan_program SET nama=$2,sumber=$3,jenis=$4,sasaran=$5,nilai=$6,bentuk=nullif($7,''),kuota=nullif($8,0),
		mulai=$9,selesai=nullif($10,'')::date,keterangan=nullif($11,''),aktif=$12 WHERE id=$1`,
		id, in.Nama, in.Sumber, in.Jenis, in.Sasaran, in.Nilai, in.Bentuk, in.Kuota, in.Mulai, in.Selesai, in.Keterangan, *in.Aktif); err == nil {
		lama, baru := app.Diff(
			map[string]any{"nama": oldNama, "sumber": oldSumber, "jenis": oldJenis, "sasaran": oldSasaran, "nilai": oldNilai, "kuota": oldKuota, "mulai": oldMulai, "selesai": oldSelesai, "aktif": oldAktif},
			map[string]any{"nama": in.Nama, "sumber": in.Sumber, "jenis": in.Jenis, "sasaran": in.Sasaran, "nilai": in.Nilai, "kuota": in.Kuota, "mulai": in.Mulai, "selesai": in.Selesai, "aktif": *in.Aktif},
			nil, nil)
		if len(baru) > 0 {
			err = app.Audit(r.Context(), tx, "update", "bantuan_program", itoa(id), map[string]any{"lama": lama, "baru": baru})
		}
	}
	if err == nil {
		err = tx.Commit(r.Context())
	}
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ---------------------------------------------------------------- penerima

const penerimaSelect = `SELECT b.id, b.program_id, bp.nama, bp.jenis, b.status, coalesce(b.penduduk_id,0), coalesce(b.keluarga_id,0),
	coalesce(pd.nama, kp.nama, ''), coalesce(pd.nik::text, kk.no_kk::text, ''),
	coalesce(rw.nama, rk.nama, ''),
	coalesce(b.tanggal_terima::text,''), coalesce(b.jumlah,-1), coalesce(b.catatan,''), coalesce(b.alasan_batal,''),
	coalesce(ud.nama,''), b.created_at::text, coalesce(us.nama,''), b.updated_at::text,
	(SELECT count(*) FROM bantuan_foto f WHERE f.penerima_id=b.id)
	FROM bantuan_penerima b
	JOIN bantuan_program bp ON bp.id=b.program_id
	LEFT JOIN penduduk pd ON pd.id=b.penduduk_id
	LEFT JOIN wilayah rw ON rw.id=pd.wilayah_id
	LEFT JOIN keluarga kk ON kk.id=b.keluarga_id
	LEFT JOIN penduduk kp ON kp.id=kk.kepala_penduduk_id
	LEFT JOIN wilayah rk ON rk.id=kk.wilayah_id
	LEFT JOIN users ud ON ud.id=b.didaftar_oleh
	LEFT JOIN users us ON us.id=b.disalurkan_oleh`

func scanPenerima(rows pgx.Rows) (map[string]any, error) {
	var id, pid, penduduk, keluarga, jumlah int64
	var nama, jenis, st, pnama, ident, wilayah, tanggal, catatan, alasan, daftarOleh, daftarAt, salurOleh, updAt string
	var foto int
	if err := rows.Scan(&id, &pid, &nama, &jenis, &st, &penduduk, &keluarga, &pnama, &ident, &wilayah, &tanggal, &jumlah, &catatan, &alasan,
		&daftarOleh, &daftarAt, &salurOleh, &updAt, &foto); err != nil {
		return nil, err
	}
	m := map[string]any{"id": id, "program_id": pid, "program": nama, "jenis": jenis, "status": st, "penduduk_id": penduduk, "keluarga_id": keluarga,
		"nama": pnama, "ident": ident, "wilayah": wilayah, "tanggal_terima": tanggal, "catatan": catatan, "alasan_batal": alasan,
		"didaftar_oleh": daftarOleh, "didaftar_pada": daftarAt, "disalurkan_oleh": salurOleh, "diperbarui": updAt, "foto": foto}
	if jumlah >= 0 {
		m["jumlah"] = jumlah
	} else {
		m["jumlah"] = nil
	}
	return m, nil
}

// Penerima: daftar penerima satu program (filter status & cari nama/NIK/No. KK), terbaru dulu.
func (h *Handler) Penerima(w http.ResponseWriter, r *http.Request) {
	id, ok := app.IDParam(r, "id")
	if !ok {
		httpx.Err(w, r, 400, "invalid_id")
		return
	}
	q := r.URL.Query()
	page, _ := strconv.Atoi(q.Get("page"))
	if page < 1 {
		page = 1
	}
	const size = 25
	status := q.Get("status")
	if !statuses[status] {
		status = ""
	}
	cari := "%" + strings.TrimSpace(q.Get("cari")) + "%"
	const where = ` WHERE b.program_id=$1 AND ($2='' OR b.status=$2) AND (coalesce(pd.nama, kp.nama,'') ILIKE $3 OR coalesce(pd.nik::text, kk.no_kk::text,'') ILIKE $3)`
	var total int
	h.DB.QueryRow(r.Context(), `SELECT count(*) FROM bantuan_penerima b LEFT JOIN penduduk pd ON pd.id=b.penduduk_id LEFT JOIN keluarga kk ON kk.id=b.keluarga_id
		LEFT JOIN penduduk kp ON kp.id=kk.kepala_penduduk_id`+where, id, status, cari).Scan(&total)
	rows, err := h.DB.Query(r.Context(), penerimaSelect+where+" ORDER BY (b.status='batal'), b.id DESC LIMIT $4 OFFSET $5", id, status, cari, size, (page-1)*size)
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	defer rows.Close()
	data := []map[string]any{}
	for rows.Next() {
		m, err := scanPenerima(rows)
		if err != nil {
			httpx.Err(w, r, 500, "internal_error")
			return
		}
		data = append(data, m)
	}
	httpx.JSON(w, 200, map[string]any{"data": data, "total": total, "page": page, "size": size})
}

// PerWarga: seluruh bantuan yang pernah/sedang diterima satu penduduk (atau KK-nya), lintas program.
func (h *Handler) PerWarga(w http.ResponseWriter, r *http.Request) {
	pid, _ := strconv.ParseInt(r.URL.Query().Get("penduduk_id"), 10, 64)
	kid, _ := strconv.ParseInt(r.URL.Query().Get("keluarga_id"), 10, 64)
	if pid <= 0 && kid <= 0 {
		httpx.Err(w, r, 400, "bad_request")
		return
	}
	rows, err := h.DB.Query(r.Context(), penerimaSelect+` WHERE (($1=0 OR b.penduduk_id=$1) AND ($2=0 OR b.keluarga_id=$2))
		OR ($1<>0 AND b.keluarga_id=(SELECT keluarga_id FROM penduduk WHERE id=$1))
		ORDER BY b.id DESC LIMIT 200`, pid, kid)
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	defer rows.Close()
	data := []map[string]any{}
	for rows.Next() {
		m, err := scanPenerima(rows)
		if err != nil {
			httpx.Err(w, r, 500, "internal_error")
			return
		}
		data = append(data, m)
	}
	httpx.JSON(w, 200, map[string]any{"data": data})
}

type daftarIn struct {
	PendudukID int64  `json:"penduduk_id"`
	KeluargaID int64  `json:"keluarga_id"`
	Catatan    string `json:"catatan"`
}

// Daftar: tambahkan penerima ke program (status terdaftar). Satu penerima hanya sekali per program.
func (h *Handler) Daftar(w http.ResponseWriter, r *http.Request) {
	id, ok := app.IDParam(r, "id")
	if !ok {
		httpx.Err(w, r, 400, "invalid_id")
		return
	}
	var in daftarIn
	if httpx.Decode(r, &in) != nil {
		httpx.Err(w, r, 400, "bad_request")
		return
	}
	in.Catatan = strings.TrimSpace(in.Catatan)
	if utf8.RuneCountInString(in.Catatan) > 500 {
		bad(w, r, "catatan")
		return
	}
	tx, err := h.DB.Begin(r.Context())
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	defer tx.Rollback(r.Context())
	var sasaran string
	var aktif bool
	var kuota int
	var selesai *time.Time
	err = tx.QueryRow(r.Context(), "SELECT sasaran, aktif, coalesce(kuota,0), selesai FROM bantuan_program WHERE id=$1 FOR UPDATE", id).Scan(&sasaran, &aktif, &kuota, &selesai)
	if errors.Is(err, pgx.ErrNoRows) {
		httpx.Err(w, r, 404, "bantuan_not_found")
		return
	}
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	if !aktif {
		httpx.Err(w, r, 409, "bantuan_closed")
		return
	}
	var pen, kel *int64
	var nama string
	if sasaran == "penduduk" {
		if in.PendudukID <= 0 || in.KeluargaID != 0 {
			bad(w, r, "penduduk_id")
			return
		}
		var status string
		if tx.QueryRow(r.Context(), "SELECT nama, status_dasar::text FROM penduduk WHERE id=$1", in.PendudukID).Scan(&nama, &status) != nil {
			httpx.Err(w, r, 422, "penduduk_not_found")
			return
		}
		if status != "hidup" {
			httpx.Err(w, r, 422, "bantuan_resident_inactive")
			return
		}
		pen = &in.PendudukID
	} else {
		if in.KeluargaID <= 0 || in.PendudukID != 0 {
			bad(w, r, "keluarga_id")
			return
		}
		if tx.QueryRow(r.Context(), "SELECT no_kk::text FROM keluarga WHERE id=$1", in.KeluargaID).Scan(&nama) != nil {
			httpx.Err(w, r, 422, "keluarga_not_found")
			return
		}
		kel = &in.KeluargaID
	}
	if kuota > 0 {
		var n int
		tx.QueryRow(r.Context(), "SELECT count(*) FROM bantuan_penerima WHERE program_id=$1 AND status<>'batal'", id).Scan(&n)
		if n >= kuota {
			httpx.ErrP(w, r, 409, "bantuan_quota_full", map[string]string{"n": strconv.Itoa(kuota)})
			return
		}
	}
	var dup int
	tx.QueryRow(r.Context(), "SELECT count(*) FROM bantuan_penerima WHERE program_id=$1 AND status<>'batal' AND penduduk_id IS NOT DISTINCT FROM $2 AND keluarga_id IS NOT DISTINCT FROM $3",
		id, pen, kel).Scan(&dup)
	if dup > 0 {
		httpx.Err(w, r, 409, "bantuan_already_registered")
		return
	}
	var pid int64
	err = tx.QueryRow(r.Context(), `INSERT INTO bantuan_penerima(program_id,penduduk_id,keluarga_id,catatan,didaftar_oleh)
		VALUES($1,$2,$3,nullif($4,''),$5) RETURNING id`, id, pen, kel, in.Catatan, auth.From(r.Context()).UserID).Scan(&pid)
	if err == nil {
		err = app.Audit(r.Context(), tx, "create", "bantuan_penerima", itoa(pid), map[string]any{"program_id": id, "penduduk_id": in.PendudukID, "keluarga_id": in.KeluargaID, "nama": nama, "catatan": in.Catatan})
	}
	if err == nil {
		err = tx.Commit(r.Context())
	}
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	httpx.JSON(w, 201, map[string]any{"id": pid})
}

type salurIn struct {
	Tanggal string `json:"tanggal"`
	Jumlah  *int64 `json:"jumlah"`
	Catatan string `json:"catatan"`
}

// Salurkan: catat bahwa bantuan sudah diterima (tanggal, jumlah, petugas). Hanya dari status terdaftar.
func (h *Handler) Salurkan(w http.ResponseWriter, r *http.Request) {
	pid, ok := app.IDParam(r, "pid")
	if !ok {
		httpx.Err(w, r, 400, "invalid_id")
		return
	}
	var in salurIn
	if httpx.Decode(r, &in) != nil {
		httpx.Err(w, r, 400, "bad_request")
		return
	}
	t, ok := tgl(in.Tanggal)
	// toleran ±24 jam terhadap zona waktu klien (sama dengan validasi tanggal lain), tidak boleh jauh di masa depan
	if !ok || t.After(tenant.Now(r.Context()).Add(24*time.Hour)) {
		bad(w, r, "tanggal")
		return
	}
	in.Catatan = strings.TrimSpace(in.Catatan)
	if utf8.RuneCountInString(in.Catatan) > 500 {
		bad(w, r, "catatan")
		return
	}
	tx, err := h.DB.Begin(r.Context())
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	defer tx.Rollback(r.Context())
	var st, jenis string
	var nilai int64
	var mulai time.Time
	err = tx.QueryRow(r.Context(), `SELECT b.status, bp.jenis, bp.nilai, bp.mulai FROM bantuan_penerima b JOIN bantuan_program bp ON bp.id=b.program_id
		WHERE b.id=$1 FOR UPDATE OF b`, pid).Scan(&st, &jenis, &nilai, &mulai)
	if errors.Is(err, pgx.ErrNoRows) {
		httpx.Err(w, r, 404, "bantuan_recipient_not_found")
		return
	}
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	if st != "terdaftar" {
		httpx.Err(w, r, 409, "bantuan_not_registered")
		return
	}
	if t.Before(mulai) {
		bad(w, r, "tanggal")
		return
	}
	jumlah := nilai
	if in.Jumlah != nil {
		jumlah = *in.Jumlah
	}
	if jumlah < 0 || jumlah > maxNilai || (jenis == "uang" && jumlah == 0) {
		bad(w, r, "jumlah")
		return
	}
	uid := auth.From(r.Context()).UserID
	if _, err = tx.Exec(r.Context(), `UPDATE bantuan_penerima SET status='diterima', tanggal_terima=$2::date, jumlah=$3,
		catatan=coalesce(nullif($4,''), catatan), disalurkan_oleh=$5, updated_at=now() WHERE id=$1`, pid, in.Tanggal, jumlah, in.Catatan, uid); err == nil {
		err = app.Audit(r.Context(), tx, "salurkan", "bantuan_penerima", itoa(pid), map[string]any{"tanggal": in.Tanggal, "jumlah": jumlah, "catatan": in.Catatan})
	}
	if err == nil {
		err = tx.Commit(r.Context())
	}
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

type batalIn struct {
	Alasan string `json:"alasan"`
}

// Batal: batalkan penerima (terdaftar atau sudah diterima) dengan alasan wajib; baris tetap ada sebagai jejak.
func (h *Handler) Batal(w http.ResponseWriter, r *http.Request) {
	pid, ok := app.IDParam(r, "pid")
	if !ok {
		httpx.Err(w, r, 400, "invalid_id")
		return
	}
	var in batalIn
	if httpx.Decode(r, &in) != nil {
		httpx.Err(w, r, 400, "bad_request")
		return
	}
	alasan, ok := teks(in.Alasan, 3, 500)
	if !ok {
		httpx.Err(w, r, 422, "bantuan_reason_required")
		return
	}
	tx, err := h.DB.Begin(r.Context())
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	defer tx.Rollback(r.Context())
	var st string
	var tanggal *string
	var jumlah *int64
	err = tx.QueryRow(r.Context(), "SELECT status, tanggal_terima::text, jumlah FROM bantuan_penerima WHERE id=$1 FOR UPDATE", pid).Scan(&st, &tanggal, &jumlah)
	if errors.Is(err, pgx.ErrNoRows) {
		httpx.Err(w, r, 404, "bantuan_recipient_not_found")
		return
	}
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	if st == "batal" {
		httpx.Err(w, r, 409, "bantuan_already_cancelled")
		return
	}
	// tanggal_terima dikosongkan agar constraint (status=diterima) = (tanggal_terima IS NOT NULL) tetap benar;
	// nilai sebelum batal tersimpan di audit_log.
	if _, err = tx.Exec(r.Context(), `UPDATE bantuan_penerima SET status='batal', alasan_batal=$2, tanggal_terima=NULL, jumlah=NULL, updated_at=now() WHERE id=$1`, pid, alasan); err == nil {
		err = app.Audit(r.Context(), tx, "batal_bantuan", "bantuan_penerima", itoa(pid), map[string]any{"alasan": alasan, "status_sebelumnya": st, "tanggal_terima": tanggal, "jumlah": jumlah})
	}
	if err == nil {
		err = tx.Commit(r.Context())
	}
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// Riwayat: jejak audit satu penerima (siapa mencatat/menyalurkan/membatalkan, kapan, apa isinya).
func (h *Handler) Riwayat(w http.ResponseWriter, r *http.Request) {
	pid, ok := app.IDParam(r, "pid")
	if !ok {
		httpx.Err(w, r, 400, "invalid_id")
		return
	}
	rows, err := h.DB.Query(r.Context(), `SELECT a.created_at::text, a.aksi, coalesce(u.nama,''), coalesce(a.data,'{}'::jsonb)
		FROM audit_log a LEFT JOIN users u ON u.id=a.user_id WHERE a.entitas='bantuan_penerima' AND a.entitas_id=$1 ORDER BY a.created_at, a.id`, itoa(pid))
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	defer rows.Close()
	data := []map[string]any{}
	for rows.Next() {
		var waktu, aksi, oleh string
		var d json.RawMessage
		if rows.Scan(&waktu, &aksi, &oleh, &d) != nil {
			httpx.Err(w, r, 500, "internal_error")
			return
		}
		data = append(data, map[string]any{"waktu": waktu, "aksi": aksi, "oleh": oleh, "data": d})
	}
	httpx.JSON(w, 200, map[string]any{"data": data})
}
