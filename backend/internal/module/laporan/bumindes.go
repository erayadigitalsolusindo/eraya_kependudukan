package laporan

// Buku Administrasi Desa bidang kependudukan (Permendagri 12/2015, Lampiran A): buku induk penduduk, buku mutasi,
// rekapitulasi jumlah penduduk akhir bulan, serta buku KTP dan KK. Berbeda dengan statistik di handler.go, buku memuat
// data pribadi (NIK, nama) sehingga TIDAK di-cache di Redis dan butuh hak baca modul `penduduk` selain `laporan`.

import (
	"context"
	"encoding/json"
	"github.com/erakependudukan/backend/internal/tenant"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/erakependudukan/backend/internal/domain"
	"github.com/erakependudukan/backend/internal/httpx"
)

const (
	bukuSizeDefault = 50
	bukuSizeMax     = 1000
	statusSemua     = "semua"
)

var likeEscaper = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

// pageOf membaca ?page & ?size (size dibatasi bukuSizeMax).
func pageOf(r *http.Request) (page, size int) {
	page, _ = strconv.Atoi(r.URL.Query().Get("page"))
	size, _ = strconv.Atoi(r.URL.Query().Get("size"))
	if page < 1 {
		page = 1
	}
	if size < 1 {
		size = bukuSizeDefault
	}
	if size > bukuSizeMax {
		size = bukuSizeMax
	}
	return
}

// filter membangun klausa WHERE berparameter ($n) secara bertahap.
type filter struct {
	conds []string
	args  []any
}

func (f *filter) add(cond string, v any) {
	f.args = append(f.args, v)
	f.conds = append(f.conds, strings.ReplaceAll(cond, "?", "$"+strconv.Itoa(len(f.args))))
}
func (f *filter) raw(cond string) { f.conds = append(f.conds, cond) }
func (f *filter) where() string {
	if len(f.conds) == 0 {
		return "true"
	}
	return strings.Join(f.conds, " AND ")
}

// limit menambahkan LIMIT/OFFSET sebagai argumen terakhir.
func (f *filter) limit(page, size int) (string, []any) {
	args := append(append([]any{}, f.args...), size, (page-1)*size)
	n := len(f.args)
	return " LIMIT $" + strconv.Itoa(n+1) + " OFFSET $" + strconv.Itoa(n+2), args
}

const wilayahSubtree = `p.wilayah_id IN (WITH RECURSIVE s AS (SELECT id FROM wilayah WHERE id=? UNION ALL
	SELECT w.id FROM wilayah w JOIN s ON w.parent_id=s.id) SELECT id FROM s)`

// ---------------------------------------------------------------- nama wilayah (dusun / RW / RT)

type wilayahNode struct {
	parent *int
	level  int
	nama   string
}

type wilayahIndex map[int]wilayahNode

func (h *Handler) wilayahIndex(ctx context.Context) (wilayahIndex, error) {
	rows, err := h.DB.Query(ctx, "SELECT id, parent_id, level, nama FROM wilayah")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := wilayahIndex{}
	for rows.Next() {
		var id int
		var n wilayahNode
		if err := rows.Scan(&id, &n.parent, &n.level, &n.nama); err != nil {
			return nil, err
		}
		out[id] = n
	}
	return out, rows.Err()
}

// Alamat wilayah satu baris: nama dusun, RW, dan RT (kosong bila tidak ada pada rantai induknya).
type alamatWilayah struct {
	Dusun string `json:"dusun"`
	RW    string `json:"rw"`
	RT    string `json:"rt"`
}

func (w wilayahIndex) alamat(id *int) alamatWilayah {
	var a alamatWilayah
	for guard := 0; id != nil && guard < 5; guard++ {
		n, ok := w[*id]
		if !ok {
			break
		}
		switch n.level {
		case 1:
			a.Dusun = n.nama
		case 2:
			a.RW = n.nama
		case 3:
			a.RT = n.nama
		}
		id = n.parent
	}
	return a
}

// ---------------------------------------------------------------- A.1 buku induk penduduk

type indukRow struct {
	No           int64  `json:"no"` // nomor urut registrasi (id penduduk)
	NIK          string `json:"nik"`
	Nama         string `json:"nama"`
	JK           string `json:"jenis_kelamin"`
	TempatLahir  string `json:"tempat_lahir"`
	TanggalLahir string `json:"tanggal_lahir"`
	Agama        *int   `json:"agama"`
	Pendidikan   *int   `json:"pendidikan"`
	Pekerjaan    *int   `json:"pekerjaan"`
	StatusKawin  *int   `json:"status_kawin"`
	WargaNegara  *int   `json:"warga_negara"`
	NoKK         string `json:"no_kk"`
	SHDK         *int   `json:"hubungan_keluarga"`
	alamatWilayah
	Alamat      string  `json:"alamat"`
	StatusDasar string  `json:"status_dasar"`
	TglStatus   *string `json:"tgl_status"` // tanggal peristiwa terakhir bila tidak lagi hidup
	Keterangan  string  `json:"keterangan"`
}

// BukuInduk: daftar penduduk (default hanya yang hidup) berurutan menurut registrasi.
// Query: status (hidup|mati|pindah|hilang|pergi|tidak_valid|semua), wilayah_id, cari, page, size.
func (h *Handler) BukuInduk(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	page, size := pageOf(r)
	status := q.Get("status")
	if status == "" {
		status = "hidup"
	}
	var f filter
	if status != statusSemua {
		switch status {
		case "hidup", "mati", "pindah", "hilang", "pergi", "tidak_valid":
			f.add("p.status_dasar=?::status_dasar", status)
		default:
			httpx.Err(w, r, 422, "bad_request")
			return
		}
	}
	if wid, _ := strconv.Atoi(q.Get("wilayah_id")); wid > 0 {
		f.add(wilayahSubtree, wid)
	}
	if c := strings.TrimSpace(q.Get("cari")); c != "" {
		f.add("(p.nama ILIKE ? OR p.nik LIKE ?)", "%"+likeEscaper.Replace(c)+"%")
	}
	ctx := r.Context()
	from := ` FROM penduduk p LEFT JOIN keluarga k ON k.id=p.keluarga_id LEFT JOIN penduduk_detail d ON d.penduduk_id=p.id WHERE ` + f.where()

	var total int64
	if err := h.DB.QueryRow(ctx, "SELECT count(*)"+from, f.args...).Scan(&total); err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	lim, args := f.limit(page, size)
	rows, err := h.DB.Query(ctx, `SELECT p.id, p.nik, p.nama, p.jenis_kelamin::text, coalesce(p.tempat_lahir,''), p.tanggal_lahir::text,
		p.agama, p.pendidikan, p.pekerjaan, p.status_kawin, p.warga_negara, coalesce(k.no_kk,''), p.hubungan_keluarga, p.wilayah_id,
		coalesce(p.alamat,''), p.status_dasar::text,
		(SELECT max(l.tgl_peristiwa)::text FROM log_penduduk l WHERE l.penduduk_id=p.id AND l.kode_peristiwa IN (2,3,4,6)),
		coalesce(d.keterangan,'')`+from+" ORDER BY p.id"+lim, args...)
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	defer rows.Close()
	type scanned struct {
		row indukRow
		wid *int
	}
	var list []scanned
	for rows.Next() {
		var s scanned
		x := &s.row
		if err := rows.Scan(&x.No, &x.NIK, &x.Nama, &x.JK, &x.TempatLahir, &x.TanggalLahir, &x.Agama, &x.Pendidikan, &x.Pekerjaan,
			&x.StatusKawin, &x.WargaNegara, &x.NoKK, &x.SHDK, &s.wid, &x.Alamat, &x.StatusDasar, &x.TglStatus, &x.Keterangan); err != nil {
			httpx.Err(w, r, 500, "internal_error")
			return
		}
		if x.StatusDasar == "hidup" {
			x.TglStatus = nil
		}
		list = append(list, s)
	}
	if err := rows.Err(); err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	rows.Close()
	wi, err := h.wilayahIndex(ctx)
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	data := make([]indukRow, 0, len(list))
	for _, s := range list {
		s.row.alamatWilayah = wi.alamat(s.wid)
		data = append(data, s.row)
	}
	httpx.JSON(w, 200, map[string]any{"data": data, "total": total, "page": page, "size": size})
}

// ---------------------------------------------------------------- A.2 buku mutasi penduduk

// Warga: jumlah menurut kewarganegaraan (WNA = kode 2; WNI = selain itu, termasuk dua kewarganegaraan & belum diisi) dan jenis kelamin.
type Warga struct {
	WNI SexCount `json:"wni"`
	WNA SexCount `json:"wna"`
}

func (w *Warga) add(wn int, sex string, n int64) {
	if wn == 2 {
		w.WNA.add(sex, n)
	} else {
		w.WNI.add(sex, n)
	}
}

func (w Warga) minus(o Warga) Warga {
	return Warga{
		WNI: SexCount{L: w.WNI.L - o.WNI.L, P: w.WNI.P - o.WNI.P},
		WNA: SexCount{L: w.WNA.L - o.WNA.L, P: w.WNA.P - o.WNA.P},
	}
}

type mutasiRow struct {
	ID           int64           `json:"id"`
	TglPeristiwa string          `json:"tgl_peristiwa"`
	TglLapor     string          `json:"tgl_lapor"`
	Kode         int             `json:"kode_peristiwa"`
	NIK          string          `json:"nik"`
	Nama         string          `json:"nama"`
	JK           string          `json:"jenis_kelamin"`
	TempatLahir  string          `json:"tempat_lahir"`
	TanggalLahir string          `json:"tanggal_lahir"`
	WargaNegara  *int            `json:"warga_negara"`
	NoKK         string          `json:"no_kk"`
	Detail       json.RawMessage `json:"detail"`
	Catatan      string          `json:"catatan"`
}

// BukuMutasi: peristiwa penduduk pada rentang tanggal (default: bulan berjalan), plus ringkasan per jenis peristiwa.
// Query: dari, sampai (YYYY-MM-DD), kode, page, size.
func (h *Handler) BukuMutasi(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	page, size := pageOf(r)
	now := tenant.Now(r.Context())
	dari := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
	sampai := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	var err error
	if s := q.Get("dari"); s != "" {
		if dari, err = time.Parse("2006-01-02", s); err != nil {
			httpx.Err(w, r, 422, "bad_request")
			return
		}
	}
	if s := q.Get("sampai"); s != "" {
		if sampai, err = time.Parse("2006-01-02", s); err != nil {
			httpx.Err(w, r, 422, "bad_request")
			return
		}
	}
	if sampai.Before(dari) {
		httpx.Err(w, r, 422, "bad_request")
		return
	}
	var f filter
	f.add("l.tgl_peristiwa >= ?::date", dari)
	f.add("l.tgl_peristiwa <= ?::date", sampai)
	if kode, _ := strconv.Atoi(q.Get("kode")); kode != 0 {
		if kode < 1 || kode > 6 {
			httpx.Err(w, r, 422, "bad_request")
			return
		}
		f.add("l.kode_peristiwa = ?", kode)
	}
	ctx := r.Context()
	from := ` FROM log_penduduk l JOIN penduduk p ON p.id=l.penduduk_id WHERE ` + f.where()

	// ringkasan per jenis peristiwa (seluruh rentang, bukan hanya halaman ini)
	sumRows, err := h.DB.Query(ctx, `SELECT l.kode_peristiwa, coalesce(p.warga_negara,1), p.jenis_kelamin::text, count(*)`+from+" GROUP BY 1,2,3", f.args...)
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	ringkasan := map[string]*Warga{}
	var total int64
	for sumRows.Next() {
		var kode, wn int
		var sex string
		var n int64
		if err := sumRows.Scan(&kode, &wn, &sex, &n); err != nil {
			sumRows.Close()
			httpx.Err(w, r, 500, "internal_error")
			return
		}
		key := strconv.Itoa(kode)
		if ringkasan[key] == nil {
			ringkasan[key] = &Warga{}
		}
		ringkasan[key].add(wn, sex, n)
		total += n
	}
	sumRows.Close()
	if err := sumRows.Err(); err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}

	lim, args := f.limit(page, size)
	rows, err := h.DB.Query(ctx, `SELECT l.id, l.tgl_peristiwa::text, l.tgl_lapor::text, l.kode_peristiwa, p.nik, p.nama, p.jenis_kelamin::text,
		coalesce(p.tempat_lahir,''), p.tanggal_lahir::text, p.warga_negara, coalesce(l.no_kk,''), l.detail, coalesce(l.catatan,'')`+from+
		" ORDER BY l.tgl_peristiwa, l.id"+lim, args...)
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	defer rows.Close()
	data := []mutasiRow{}
	for rows.Next() {
		var x mutasiRow
		if err := rows.Scan(&x.ID, &x.TglPeristiwa, &x.TglLapor, &x.Kode, &x.NIK, &x.Nama, &x.JK, &x.TempatLahir, &x.TanggalLahir,
			&x.WargaNegara, &x.NoKK, &x.Detail, &x.Catatan); err != nil {
			httpx.Err(w, r, 500, "internal_error")
			return
		}
		data = append(data, x)
	}
	if err := rows.Err(); err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	httpx.JSON(w, 200, map[string]any{"data": data, "total": total, "page": page, "size": size,
		"dari": dari.Format("2006-01-02"), "sampai": sampai.Format("2006-01-02"), "ringkasan": ringkasan})
}

// ---------------------------------------------------------------- A.3 rekapitulasi jumlah penduduk akhir bulan

type rekapBulan struct {
	Bulan    int              `json:"bulan"`
	Awal     Warga            `json:"awal"`
	Kejadian map[string]Warga `json:"kejadian"` // kunci = kode peristiwa
	Akhir    Warga            `json:"akhir"`
}

// rekonstruksi mengisi Awal/Akhir tiap bulan dengan menelusuri mundur dari jumlah akhir Desember
// (`akhirTahun`) dan perubahan bersih tiap bulan (`net`).
func rekonstruksi(months []rekapBulan, net []Warga, akhirTahun Warga) {
	cur := akhirTahun
	for m := len(months) - 1; m >= 0; m-- {
		months[m].Akhir = cur
		cur = cur.minus(net[m])
		months[m].Awal = cur
	}
}

func (h *Handler) aliveByWarga(ctx context.Context) (Warga, error) {
	var out Warga
	rows, err := h.DB.Query(ctx, "SELECT coalesce(warga_negara,1), jenis_kelamin::text, count(*) FROM penduduk WHERE status_dasar='hidup' GROUP BY 1,2")
	if err != nil {
		return out, err
	}
	defer rows.Close()
	for rows.Next() {
		var wn int
		var sex string
		var n int64
		if err := rows.Scan(&wn, &sex, &n); err != nil {
			return out, err
		}
		out.add(wn, sex, n)
	}
	return out, rows.Err()
}

// netAfterWarga: perubahan bersih penduduk hidup akibat peristiwa pada/setelah `t`.
func (h *Handler) netAfterWarga(ctx context.Context, t time.Time) (Warga, error) {
	var out Warga
	rows, err := h.DB.Query(ctx, `SELECT l.kode_peristiwa, coalesce(p.warga_negara,1), p.jenis_kelamin::text, count(*)
		FROM log_penduduk l JOIN penduduk p ON p.id=l.penduduk_id WHERE l.tgl_peristiwa >= $1 GROUP BY 1,2,3`, t)
	if err != nil {
		return out, err
	}
	defer rows.Close()
	for rows.Next() {
		var kode, wn int
		var sex string
		var n int64
		if err := rows.Scan(&kode, &wn, &sex, &n); err != nil {
			return out, err
		}
		out.add(wn, sex, n*delta(kode))
	}
	return out, rows.Err()
}

// BukuRekap: jumlah penduduk awal bulan, penambahan, pengurangan, dan akhir bulan menurut WNI/WNA & jenis kelamin untuk satu tahun.
// Awal/akhir direkonstruksi mundur dari jumlah hidup saat ini (sama seperti rekap mutasi di Statistik).
func (h *Handler) BukuRekap(w http.ResponseWriter, r *http.Request) {
	tahun, err := strconv.Atoi(r.URL.Query().Get("tahun"))
	if err != nil {
		tahun = tenant.Now(r.Context()).Year()
	}
	if tahun < 2000 || tahun > 2100 {
		httpx.Err(w, r, 422, "bad_request")
		return
	}
	ctx := r.Context()
	from, to := time.Date(tahun, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(tahun+1, 1, 1, 0, 0, 0, 0, time.UTC)
	rows, err := h.DB.Query(ctx, `SELECT date_part('month', l.tgl_peristiwa)::int, l.kode_peristiwa, coalesce(p.warga_negara,1), p.jenis_kelamin::text, count(*)
		FROM log_penduduk l JOIN penduduk p ON p.id=l.penduduk_id WHERE l.tgl_peristiwa >= $1 AND l.tgl_peristiwa < $2 GROUP BY 1,2,3,4`, from, to)
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	months := make([]rekapBulan, 12)
	net := make([]Warga, 12)
	for i := range months {
		months[i] = rekapBulan{Bulan: i + 1, Kejadian: map[string]Warga{}}
	}
	for rows.Next() {
		var m, kode, wn int
		var sex string
		var n int64
		if err := rows.Scan(&m, &kode, &wn, &sex, &n); err != nil {
			rows.Close()
			httpx.Err(w, r, 500, "internal_error")
			return
		}
		key := strconv.Itoa(kode)
		c := months[m-1].Kejadian[key]
		c.add(wn, sex, n)
		months[m-1].Kejadian[key] = c
		net[m-1].add(wn, sex, n*delta(kode))
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	alive, err := h.aliveByWarga(ctx)
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	after, err := h.netAfterWarga(ctx, to)
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	rekonstruksi(months, net, alive.minus(after))
	var kk int64
	if err := h.DB.QueryRow(ctx, "SELECT count(DISTINCT keluarga_id) FROM penduduk WHERE status_dasar='hidup'").Scan(&kk); err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	httpx.JSON(w, 200, map[string]any{"tahun": tahun, "bulan": months, "sekarang": alive, "keluarga_sekarang": kk})
}

// ---------------------------------------------------------------- A.5 buku KTP dan KK

// wajibKTP: penduduk hidup yang wajib memiliki KTP — berumur ≥ 17 tahun atau sudah/pernah kawin.
const wajibKTP = `p.status_dasar='hidup' AND (age(current_date, p.tanggal_lahir) >= interval '17 years' OR p.status_kawin IN (2,3,4))`

type ktpRow struct {
	ID           int64   `json:"id"`
	NIK          string  `json:"nik"`
	Nama         string  `json:"nama"`
	JK           string  `json:"jenis_kelamin"`
	TanggalLahir string  `json:"tanggal_lahir"`
	StatusKawin  *int    `json:"status_kawin"`
	KtpEl        int     `json:"ktp_el"` // 0 = belum diisi
	NoKK         string  `json:"no_kk"`
	Kepala       string  `json:"kepala_keluarga"`
	TglCetakKK   *string `json:"tgl_cetak_kk"`
	alamatWilayah
	AdaScan bool `json:"ada_scan"` // berkas KTP sudah diunggah
}

// BukuKTP: penduduk wajib KTP beserta status KTP-el dan KK-nya. Query: status (kode ktp_el, 0 = belum diisi), cari, page, size.
func (h *Handler) BukuKTP(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	page, size := pageOf(r)
	ctx := r.Context()
	var f filter
	f.raw(wajibKTP)
	if s := q.Get("status"); s != "" {
		code, err := strconv.Atoi(s)
		if err != nil || code < 0 || (code > 0 && !domain.ValidRef("ktp_el", code)) {
			httpx.Err(w, r, 422, "bad_request")
			return
		}
		f.add("coalesce(d.ktp_el,0) = ?", code)
	}
	if c := strings.TrimSpace(q.Get("cari")); c != "" {
		f.add("(p.nama ILIKE ? OR p.nik LIKE ?)", "%"+likeEscaper.Replace(c)+"%")
	}
	from := ` FROM penduduk p LEFT JOIN penduduk_detail d ON d.penduduk_id=p.id LEFT JOIN keluarga k ON k.id=p.keluarga_id
		LEFT JOIN penduduk kp ON kp.id=k.kepala_penduduk_id WHERE ` + f.where()
	var total int64
	if err := h.DB.QueryRow(ctx, "SELECT count(*)"+from, f.args...).Scan(&total); err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	lim, args := f.limit(page, size)
	rows, err := h.DB.Query(ctx, `SELECT p.id, p.nik, p.nama, p.jenis_kelamin::text, p.tanggal_lahir::text, p.status_kawin, coalesce(d.ktp_el,0),
		coalesce(k.no_kk,''), coalesce(kp.nama,''), k.tgl_cetak_kk::text, p.wilayah_id,
		EXISTS (SELECT 1 FROM penduduk_ktp t WHERE t.penduduk_id=p.id)`+from+" ORDER BY k.no_kk NULLS LAST, p.hubungan_keluarga NULLS LAST, p.id"+lim, args...)
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	defer rows.Close()
	type scanned struct {
		row ktpRow
		wid *int
	}
	var list []scanned
	for rows.Next() {
		var s scanned
		x := &s.row
		if err := rows.Scan(&x.ID, &x.NIK, &x.Nama, &x.JK, &x.TanggalLahir, &x.StatusKawin, &x.KtpEl, &x.NoKK, &x.Kepala, &x.TglCetakKK, &s.wid, &x.AdaScan); err != nil {
			httpx.Err(w, r, 500, "internal_error")
			return
		}
		list = append(list, s)
	}
	if err := rows.Err(); err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	rows.Close()

	// rekap status KTP-el seluruh penduduk wajib KTP (tidak tergantung filter/halaman)
	sumRows, err := h.DB.Query(ctx, `SELECT coalesce(d.ktp_el,0), count(*) FROM penduduk p LEFT JOIN penduduk_detail d ON d.penduduk_id=p.id
		WHERE `+wajibKTP+" GROUP BY 1")
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	rekap := map[string]int64{}
	for sumRows.Next() {
		var code int
		var n int64
		if err := sumRows.Scan(&code, &n); err != nil {
			sumRows.Close()
			httpx.Err(w, r, 500, "internal_error")
			return
		}
		rekap[strconv.Itoa(code)] = n
	}
	sumRows.Close()
	if err := sumRows.Err(); err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	wi, err := h.wilayahIndex(ctx)
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	data := make([]ktpRow, 0, len(list))
	for _, s := range list {
		s.row.alamatWilayah = wi.alamat(s.wid)
		data = append(data, s.row)
	}
	httpx.JSON(w, 200, map[string]any{"data": data, "total": total, "page": page, "size": size, "rekap": rekap})
}

type kkRow struct {
	ID         int64   `json:"id"`
	NoKK       string  `json:"no_kk"`
	Kepala     string  `json:"kepala_keluarga"`
	NIKKepala  string  `json:"nik_kepala"`
	Alamat     string  `json:"alamat"`
	TglCetakKK *string `json:"tgl_cetak_kk"`
	Anggota    int64   `json:"anggota"` // anggota yang masih hidup
	alamatWilayah
}

// BukuKK: kartu keluarga yang masih punya anggota hidup. Query: cetak (sudah|belum — tanggal cetak KK terisi), cari, page, size.
func (h *Handler) BukuKK(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	page, size := pageOf(r)
	ctx := r.Context()
	var f filter
	switch q.Get("cetak") {
	case "":
	case "sudah":
		f.raw("k.tgl_cetak_kk IS NOT NULL")
	case "belum":
		f.raw("k.tgl_cetak_kk IS NULL")
	default:
		httpx.Err(w, r, 422, "bad_request")
		return
	}
	if c := strings.TrimSpace(q.Get("cari")); c != "" {
		f.add("(k.no_kk LIKE ? OR kp.nama ILIKE ?)", "%"+likeEscaper.Replace(c)+"%")
	}
	from := ` FROM keluarga k JOIN (SELECT keluarga_id, count(*) n FROM penduduk WHERE status_dasar='hidup' GROUP BY 1) c ON c.keluarga_id=k.id
		LEFT JOIN penduduk kp ON kp.id=k.kepala_penduduk_id WHERE ` + f.where()
	var total int64
	if err := h.DB.QueryRow(ctx, "SELECT count(*)"+from, f.args...).Scan(&total); err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	lim, args := f.limit(page, size)
	rows, err := h.DB.Query(ctx, `SELECT k.id, k.no_kk, coalesce(kp.nama,''), coalesce(kp.nik,''), coalesce(k.alamat,''), k.tgl_cetak_kk::text, c.n, k.wilayah_id`+
		from+" ORDER BY k.no_kk"+lim, args...)
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	defer rows.Close()
	type scanned struct {
		row kkRow
		wid *int
	}
	var list []scanned
	for rows.Next() {
		var s scanned
		x := &s.row
		if err := rows.Scan(&x.ID, &x.NoKK, &x.Kepala, &x.NIKKepala, &x.Alamat, &x.TglCetakKK, &x.Anggota, &s.wid); err != nil {
			httpx.Err(w, r, 500, "internal_error")
			return
		}
		list = append(list, s)
	}
	if err := rows.Err(); err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	rows.Close()
	var sudah, belum int64
	if err := h.DB.QueryRow(ctx, `SELECT count(*) FILTER (WHERE k.tgl_cetak_kk IS NOT NULL), count(*) FILTER (WHERE k.tgl_cetak_kk IS NULL)
		FROM keluarga k WHERE EXISTS (SELECT 1 FROM penduduk p WHERE p.keluarga_id=k.id AND p.status_dasar='hidup')`).Scan(&sudah, &belum); err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	wi, err := h.wilayahIndex(ctx)
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	data := make([]kkRow, 0, len(list))
	for _, s := range list {
		s.row.alamatWilayah = wi.alamat(s.wid)
		data = append(data, s.row)
	}
	httpx.JSON(w, 200, map[string]any{"data": data, "total": total, "page": page, "size": size, "rekap": map[string]int64{"sudah": sudah, "belum": belum}})
}

// ---------------------------------------------------------------- A.4 buku penduduk sementara

type sementaraRow struct {
	ID           int64   `json:"id"`
	NIK          string  `json:"nik"`
	Nama         string  `json:"nama"`
	JK           string  `json:"jenis_kelamin"`
	TempatLahir  string  `json:"tempat_lahir"`
	TanggalLahir string  `json:"tanggal_lahir"`
	Pekerjaan    *int    `json:"pekerjaan"`
	WargaNegara  *int    `json:"warga_negara"`
	DatangDari   string  `json:"datang_dari"`
	Maksud       string  `json:"maksud"`
	TglDatang    *string `json:"tgl_datang"`
	TglPergi     *string `json:"tgl_pergi"`
	Alamat       string  `json:"alamat"` // alamat yang didatangi
	StatusDasar  string  `json:"status_dasar"`
	Keterangan   string  `json:"keterangan"`
	alamatWilayah
}

// BukuSementara: penduduk bertempat tinggal sementara (status_tinggal='sementara') beserta asal, maksud, tanggal datang dan pergi.
// Query: status (hidup = masih tinggal, default | mati|pindah|hilang|pergi | semua), cari, page, size.
func (h *Handler) BukuSementara(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	page, size := pageOf(r)
	status := q.Get("status")
	if status == "" {
		status = "hidup"
	}
	var f filter
	f.raw("p.status_tinggal='sementara'")
	if status != statusSemua {
		switch status {
		case "hidup", "mati", "pindah", "hilang", "pergi":
			f.add("p.status_dasar=?::status_dasar", status)
		default:
			httpx.Err(w, r, 422, "bad_request")
			return
		}
	}
	if c := strings.TrimSpace(q.Get("cari")); c != "" {
		f.add("(p.nama ILIKE ? OR p.nik LIKE ?)", "%"+likeEscaper.Replace(c)+"%")
	}
	ctx := r.Context()
	from := ` FROM penduduk p LEFT JOIN penduduk_detail d ON d.penduduk_id=p.id
		LEFT JOIN LATERAL (SELECT l.tgl_peristiwa::text tgl, l.detail FROM log_penduduk l WHERE l.penduduk_id=p.id AND l.kode_peristiwa=5
			ORDER BY l.tgl_peristiwa DESC LIMIT 1) dt ON true WHERE ` + f.where()
	var total int64
	if err := h.DB.QueryRow(ctx, "SELECT count(*)"+from, f.args...).Scan(&total); err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	lim, args := f.limit(page, size)
	rows, err := h.DB.Query(ctx, `SELECT p.id, p.nik, p.nama, p.jenis_kelamin::text, coalesce(p.tempat_lahir,''), p.tanggal_lahir::text, p.pekerjaan, p.warga_negara,
		coalesce(dt.detail->>'alamat_asal', d.alamat_sebelumnya, ''), coalesce(dt.detail->>'maksud_tujuan_kedatangan',''), dt.tgl,
		(SELECT max(l.tgl_peristiwa)::text FROM log_penduduk l WHERE l.penduduk_id=p.id AND l.kode_peristiwa IN (2,3,4,6)),
		coalesce(p.alamat,''), p.status_dasar::text, coalesce(d.keterangan,''), p.wilayah_id`+from+" ORDER BY dt.tgl NULLS LAST, p.id"+lim, args...)
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	defer rows.Close()
	type scanned struct {
		row sementaraRow
		wid *int
	}
	var list []scanned
	for rows.Next() {
		var s scanned
		x := &s.row
		if err := rows.Scan(&x.ID, &x.NIK, &x.Nama, &x.JK, &x.TempatLahir, &x.TanggalLahir, &x.Pekerjaan, &x.WargaNegara, &x.DatangDari, &x.Maksud,
			&x.TglDatang, &x.TglPergi, &x.Alamat, &x.StatusDasar, &x.Keterangan, &s.wid); err != nil {
			httpx.Err(w, r, 500, "internal_error")
			return
		}
		if x.StatusDasar == "hidup" {
			x.TglPergi = nil
		}
		list = append(list, s)
	}
	if err := rows.Err(); err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	rows.Close()
	wi, err := h.wilayahIndex(ctx)
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	data := make([]sementaraRow, 0, len(list))
	for _, s := range list {
		s.row.alamatWilayah = wi.alamat(s.wid)
		data = append(data, s.row)
	}
	httpx.JSON(w, 200, map[string]any{"data": data, "total": total, "page": page, "size": size})
}
