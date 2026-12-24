package kas

import (
	"errors"
	"github.com/erakependudukan/backend/internal/tenant"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/erakependudukan/backend/internal/app"
	"github.com/erakependudukan/backend/internal/auth"
	"github.com/erakependudukan/backend/internal/httpx"
	"github.com/jackc/pgx/v5"
)

const maxJumlah = 100_000_000_000

var periodeRe = regexp.MustCompile(`^[0-9]{4}-(0[1-9]|1[0-2])$`)

func tglOK(s string) bool {
	d, err := time.Parse("2006-01-02", s)
	return err == nil && d.Year() >= 2000
}

// ---------------------------------------------------------------- ringkasan

// Ringkasan: saldo total, rekap per bulan pada satu tahun, pengeluaran/pemasukan per kategori, dan tunggakan iuran.
func (h *Handler) Ringkasan(w http.ResponseWriter, r *http.Request) {
	tahun, _ := strconv.Atoi(r.URL.Query().Get("tahun"))
	if tahun < 2000 || tahun > 2100 {
		tahun = tenant.Now(r.Context()).Year()
	}
	ctx := r.Context()
	var masuk, keluar, tunggakan, jmlTunggakan int64
	h.DB.QueryRow(ctx, `SELECT coalesce(sum(jumlah) FILTER (WHERE jenis='masuk'),0), coalesce(sum(jumlah) FILTER (WHERE jenis='keluar'),0)
		FROM kas_transaksi WHERE status='sah'`).Scan(&masuk, &keluar)
	h.DB.QueryRow(ctx, `SELECT coalesce(sum(nominal),0), count(*) FROM iuran_tagihan WHERE status='belum'`).Scan(&tunggakan, &jmlTunggakan)

	bulan := make([]map[string]any, 12)
	for i := range bulan {
		bulan[i] = map[string]any{"bulan": i + 1, "masuk": int64(0), "keluar": int64(0)}
	}
	rows, err := h.DB.Query(ctx, `SELECT extract(month FROM tanggal)::int, jenis, sum(jumlah) FROM kas_transaksi
		WHERE status='sah' AND extract(year FROM tanggal)=$1 GROUP BY 1,2`, tahun)
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	for rows.Next() {
		var m int
		var j string
		var s int64
		if rows.Scan(&m, &j, &s) == nil && m >= 1 && m <= 12 {
			bulan[m-1][j] = s
		}
	}
	rows.Close()

	kat := []map[string]any{}
	kr, err := h.DB.Query(ctx, `SELECT jenis, kategori, sum(jumlah) FROM kas_transaksi
		WHERE status='sah' AND extract(year FROM tanggal)=$1 GROUP BY 1,2 ORDER BY 1, 3 DESC`, tahun)
	if err == nil {
		for kr.Next() {
			var j, k string
			var s int64
			if kr.Scan(&j, &k, &s) == nil {
				kat = append(kat, map[string]any{"jenis": j, "kategori": k, "jumlah": s})
			}
		}
		kr.Close()
	}

	// Bulan berjalan (zona waktu desa): saldo awal bulan, masuk/keluar bulan ini, dan rincian per kategori — untuk tampilan awam.
	now := tenant.Now(ctx)
	awal := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC).Format("2006-01-02")
	var saldoAwal, masukBln, keluarBln int64
	h.DB.QueryRow(ctx, `SELECT coalesce(sum(CASE WHEN jenis='masuk' THEN jumlah ELSE -jumlah END),0) FROM kas_transaksi
		WHERE status='sah' AND tanggal < $1::date`, awal).Scan(&saldoAwal)
	h.DB.QueryRow(ctx, `SELECT coalesce(sum(jumlah) FILTER (WHERE jenis='masuk'),0), coalesce(sum(jumlah) FILTER (WHERE jenis='keluar'),0)
		FROM kas_transaksi WHERE status='sah' AND tanggal >= $1::date AND tanggal < ($1::date + interval '1 month')`, awal).Scan(&masukBln, &keluarBln)
	katBln := []map[string]any{}
	if br, err := h.DB.Query(ctx, `SELECT jenis, kategori, sum(jumlah) FROM kas_transaksi
		WHERE status='sah' AND tanggal >= $1::date AND tanggal < ($1::date + interval '1 month') GROUP BY 1,2 ORDER BY 1, 3 DESC`, awal); err == nil {
		for br.Next() {
			var j, k string
			var s int64
			if br.Scan(&j, &k, &s) == nil {
				katBln = append(katBln, map[string]any{"jenis": j, "kategori": k, "jumlah": s})
			}
		}
		br.Close()
	}
	// Saldo awal tahun yang dipilih = semua transaksi sah sebelum 1 Januari tahun itu.
	var saldoAwalTahun int64
	h.DB.QueryRow(ctx, `SELECT coalesce(sum(CASE WHEN jenis='masuk' THEN jumlah ELSE -jumlah END),0) FROM kas_transaksi
		WHERE status='sah' AND tanggal < make_date($1,1,1)`, tahun).Scan(&saldoAwalTahun)
	httpx.JSON(w, 200, map[string]any{"tahun": tahun, "total_masuk": masuk, "total_keluar": keluar, "saldo": masuk - keluar,
		"saldo_awal_tahun": saldoAwalTahun,
		"tunggakan": tunggakan, "jumlah_tunggakan": jmlTunggakan, "bulan": bulan, "kategori": kat,
		"bulan_ini": map[string]any{"periode": awal[:7], "saldo_awal": saldoAwal, "masuk": masukBln, "keluar": keluarBln, "kategori": katBln}})
}

// ---------------------------------------------------------------- transaksi

func (h *Handler) ListTransaksi(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	page, _ := strconv.Atoi(q.Get("page"))
	if page < 1 {
		page = 1
	}
	const size = 20
	jenis := q.Get("jenis")
	if jenis != "masuk" && jenis != "keluar" {
		jenis = ""
	}
	dari, sampai := q.Get("dari"), q.Get("sampai")
	if !tglOK(dari) {
		dari = ""
	}
	if !tglOK(sampai) {
		sampai = ""
	}
	const where = ` FROM kas_transaksi WHERE ($1='' OR jenis=$1) AND ($2='' OR tanggal>=$2::date) AND ($3='' OR tanggal<=$3::date)
		AND ($4='' OR kategori ILIKE '%'||$4||'%' OR coalesce(pihak,'') ILIKE '%'||$4||'%' OR coalesce(keterangan,'') ILIKE '%'||$4||'%')`
	cari := strings.TrimSpace(q.Get("cari"))
	var total int
	h.DB.QueryRow(r.Context(), "SELECT count(*)"+where, jenis, dari, sampai, cari).Scan(&total)
	rows, err := h.DB.Query(r.Context(), `SELECT id, tanggal::text, jenis, kategori, jumlah, coalesce(pihak,''), coalesce(keterangan,''),
		status, coalesce(alasan_batal,''), tagihan_id IS NOT NULL`+where+` ORDER BY tanggal DESC, id DESC LIMIT $5 OFFSET $6`,
		jenis, dari, sampai, cari, size, (page-1)*size)
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	defer rows.Close()
	data := []map[string]any{}
	for rows.Next() {
		var id, jumlah int64
		var tgl, j, kat, pihak, ket, st, alasan string
		var iuran bool
		if err := rows.Scan(&id, &tgl, &j, &kat, &jumlah, &pihak, &ket, &st, &alasan, &iuran); err != nil {
			httpx.Err(w, r, 500, "internal_error")
			return
		}
		data = append(data, map[string]any{"id": id, "tanggal": tgl, "jenis": j, "kategori": kat, "jumlah": jumlah, "pihak": pihak,
			"keterangan": ket, "status": st, "alasan_batal": alasan, "dari_iuran": iuran})
	}
	httpx.JSON(w, 200, map[string]any{"data": data, "total": total, "page": page, "size": size})
}

type transaksiIn struct {
	Tanggal    string `json:"tanggal"`
	Jenis      string `json:"jenis"`
	Kategori   string `json:"kategori"`
	Jumlah     int64  `json:"jumlah"`
	Pihak      string `json:"pihak"`
	Keterangan string `json:"keterangan"`
}

func (in *transaksiIn) valid() bool {
	in.Kategori, in.Pihak, in.Keterangan = strings.TrimSpace(in.Kategori), strings.TrimSpace(in.Pihak), strings.TrimSpace(in.Keterangan)
	return (in.Jenis == "masuk" || in.Jenis == "keluar") && tglOK(in.Tanggal) && in.Tanggal <= time.Now().AddDate(0, 0, 1).Format("2006-01-02") &&
		len(in.Kategori) > 0 && len([]rune(in.Kategori)) <= 60 && in.Jumlah > 0 && in.Jumlah <= maxJumlah &&
		len([]rune(in.Pihak)) <= 120 && len([]rune(in.Keterangan)) <= 500
}

func (h *Handler) CreateTransaksi(w http.ResponseWriter, r *http.Request) {
	var in transaksiIn
	if httpx.Decode(r, &in) != nil || !in.valid() {
		httpx.Err(w, r, 422, "kas_input_invalid")
		return
	}
	var id int64
	err := h.DB.QueryRow(r.Context(), `INSERT INTO kas_transaksi(tanggal,jenis,kategori,jumlah,pihak,keterangan,dibuat_oleh)
		VALUES($1,$2,$3,$4,nullif($5,''),nullif($6,''),$7) RETURNING id`,
		in.Tanggal, in.Jenis, in.Kategori, in.Jumlah, in.Pihak, in.Keterangan, auth.From(r.Context()).UserID).Scan(&id)
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	httpx.JSON(w, 201, map[string]any{"id": id})
}

// BatalTransaksi membatalkan transaksi (dengan alasan); bila dari pembayaran iuran, tagihannya kembali "belum".
func (h *Handler) BatalTransaksi(w http.ResponseWriter, r *http.Request) {
	id, ok := app.IDParam(r, "id")
	var in struct {
		Alasan string `json:"alasan"`
	}
	if !ok || httpx.Decode(r, &in) != nil || strings.TrimSpace(in.Alasan) == "" || len([]rune(in.Alasan)) > 300 {
		httpx.Err(w, r, 422, "kas_cancel_reason_required")
		return
	}
	tx, err := h.DB.Begin(r.Context())
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	defer tx.Rollback(r.Context())
	var st string
	err = tx.QueryRow(r.Context(), "SELECT status FROM kas_transaksi WHERE id=$1 FOR UPDATE", id).Scan(&st)
	if errors.Is(err, pgx.ErrNoRows) {
		httpx.Err(w, r, 404, "kas_not_found")
		return
	}
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	if st != "sah" {
		httpx.Err(w, r, 409, "kas_already_cancelled")
		return
	}
	// tagihan dilepas lebih dulu (CHECK status/transaksi_id), lalu transaksi dibatalkan
	if _, err = tx.Exec(r.Context(), "UPDATE iuran_tagihan SET status='belum', transaksi_id=NULL, tanggal_bayar=NULL WHERE transaksi_id=$1", id); err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	if _, err = tx.Exec(r.Context(), "UPDATE kas_transaksi SET status='batal', alasan_batal=$2 WHERE id=$1", id, strings.TrimSpace(in.Alasan)); err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	if err = tx.Commit(r.Context()); err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ---------------------------------------------------------------- jenis iuran

func (h *Handler) ListJenis(w http.ResponseWriter, r *http.Request) {
	rows, err := h.DB.Query(r.Context(), "SELECT id, nama, nominal, aktif FROM iuran_jenis ORDER BY aktif DESC, nama")
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	defer rows.Close()
	data := []map[string]any{}
	for rows.Next() {
		var id, nominal int64
		var nama string
		var aktif bool
		if rows.Scan(&id, &nama, &nominal, &aktif) == nil {
			data = append(data, map[string]any{"id": id, "nama": nama, "nominal": nominal, "aktif": aktif})
		}
	}
	httpx.JSON(w, 200, map[string]any{"data": data})
}

type jenisIn struct {
	Nama    string `json:"nama"`
	Nominal int64  `json:"nominal"`
	Aktif   *bool  `json:"aktif"`
}

func (in *jenisIn) valid() bool {
	in.Nama = strings.TrimSpace(in.Nama)
	return in.Nama != "" && len([]rune(in.Nama)) <= 60 && in.Nominal >= 0 && in.Nominal <= maxJumlah
}

func (h *Handler) CreateJenis(w http.ResponseWriter, r *http.Request) {
	var in jenisIn
	if httpx.Decode(r, &in) != nil || !in.valid() {
		httpx.Err(w, r, 422, "iuran_input_invalid")
		return
	}
	var id int64
	if err := h.DB.QueryRow(r.Context(), "INSERT INTO iuran_jenis(nama,nominal) VALUES($1,$2) RETURNING id", in.Nama, in.Nominal).Scan(&id); err != nil {
		if app.IsUnique(err) {
			httpx.Err(w, r, 409, "iuran_name_taken")
			return
		}
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	httpx.JSON(w, 201, map[string]any{"id": id})
}

func (h *Handler) UpdateJenis(w http.ResponseWriter, r *http.Request) {
	id, ok := app.IDParam(r, "id")
	var in jenisIn
	if !ok || httpx.Decode(r, &in) != nil || !in.valid() {
		httpx.Err(w, r, 422, "iuran_input_invalid")
		return
	}
	aktif := true
	if in.Aktif != nil {
		aktif = *in.Aktif
	}
	tag, err := h.DB.Exec(r.Context(), "UPDATE iuran_jenis SET nama=$1, nominal=$2, aktif=$3 WHERE id=$4", in.Nama, in.Nominal, aktif, id)
	if err != nil {
		if app.IsUnique(err) {
			httpx.Err(w, r, 409, "iuran_name_taken")
			return
		}
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	if tag.RowsAffected() == 0 {
		httpx.Err(w, r, 404, "iuran_not_found")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ---------------------------------------------------------------- tagihan

func (h *Handler) ListTagihan(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	page, _ := strconv.Atoi(q.Get("page"))
	if page < 1 {
		page = 1
	}
	const size = 25
	periode := q.Get("periode")
	if !periodeRe.MatchString(periode) {
		periode = ""
	}
	jid, _ := strconv.ParseInt(q.Get("jenis_id"), 10, 64)
	status := q.Get("status")
	if status != "belum" && status != "lunas" {
		status = ""
	}
	cari := "%" + strings.TrimSpace(q.Get("cari")) + "%"
	const from = ` FROM iuran_tagihan t JOIN iuran_jenis j ON j.id=t.jenis_id JOIN keluarga k ON k.id=t.keluarga_id
		LEFT JOIN penduduk p ON p.id=k.kepala_penduduk_id
		WHERE ($1='' OR t.periode=$1) AND ($2=0 OR t.jenis_id=$2) AND ($3='' OR t.status=$3)
		AND (coalesce(p.nama,'') ILIKE $4 OR k.no_kk ILIKE $4)`
	var total int
	var sumBelum, sumLunas int64
	h.DB.QueryRow(r.Context(), `SELECT count(*), coalesce(sum(t.nominal) FILTER (WHERE t.status='belum'),0), coalesce(sum(t.nominal) FILTER (WHERE t.status='lunas'),0)`+from,
		periode, jid, status, cari).Scan(&total, &sumBelum, &sumLunas)
	rows, err := h.DB.Query(r.Context(), `SELECT t.id, t.periode, j.nama, t.nominal, t.status, coalesce(t.tanggal_bayar::text,''), k.no_kk, coalesce(p.nama,''),
		coalesce(k.alamat,'')`+from+` ORDER BY t.periode DESC, t.status DESC, p.nama LIMIT $5 OFFSET $6`, periode, jid, status, cari, size, (page-1)*size)
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	defer rows.Close()
	data := []map[string]any{}
	for rows.Next() {
		var id, nominal int64
		var per, jn, st, tb, nokk, kepala, alamat string
		if err := rows.Scan(&id, &per, &jn, &nominal, &st, &tb, &nokk, &kepala, &alamat); err != nil {
			httpx.Err(w, r, 500, "internal_error")
			return
		}
		data = append(data, map[string]any{"id": id, "periode": per, "jenis": jn, "nominal": nominal, "status": st, "tanggal_bayar": tb,
			"no_kk": nokk, "kepala": kepala, "alamat": alamat})
	}
	httpx.JSON(w, 200, map[string]any{"data": data, "total": total, "page": page, "size": size,
		"total_belum": sumBelum, "total_lunas": sumLunas})
}

// GenerateTagihan membuat tagihan satu jenis iuran untuk seluruh keluarga yang masih punya anggota hidup. Idempotent.
func (h *Handler) GenerateTagihan(w http.ResponseWriter, r *http.Request) {
	var in struct {
		JenisID int64  `json:"jenis_id"`
		Periode string `json:"periode"`
	}
	if httpx.Decode(r, &in) != nil || in.JenisID <= 0 || !periodeRe.MatchString(in.Periode) {
		httpx.Err(w, r, 422, "iuran_input_invalid")
		return
	}
	var nominal int64
	var aktif bool
	if err := h.DB.QueryRow(r.Context(), "SELECT nominal, aktif FROM iuran_jenis WHERE id=$1", in.JenisID).Scan(&nominal, &aktif); err != nil {
		httpx.Err(w, r, 404, "iuran_not_found")
		return
	}
	if !aktif {
		httpx.Err(w, r, 422, "iuran_inactive")
		return
	}
	tag, err := h.DB.Exec(r.Context(), `INSERT INTO iuran_tagihan(jenis_id,keluarga_id,periode,nominal)
		SELECT $1, k.id, $2, $3 FROM keluarga k
		WHERE EXISTS (SELECT 1 FROM penduduk p WHERE p.keluarga_id=k.id AND p.status_dasar='hidup')
		ON CONFLICT (desa_id, jenis_id, keluarga_id, periode) DO NOTHING`, in.JenisID, in.Periode, nominal)
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	httpx.JSON(w, 200, map[string]any{"dibuat": tag.RowsAffected()})
}

// BayarTagihan menandai tagihan lunas dan mencatat uang masuk ke buku kas dalam satu transaksi database.
func (h *Handler) BayarTagihan(w http.ResponseWriter, r *http.Request) {
	id, ok := app.IDParam(r, "id")
	var in struct {
		Tanggal string `json:"tanggal"`
		Jumlah  int64  `json:"jumlah"` // opsional; kosong = nominal tagihan
	}
	if !ok || httpx.Decode(r, &in) != nil || !tglOK(in.Tanggal) || in.Jumlah < 0 || in.Jumlah > maxJumlah {
		httpx.Err(w, r, 422, "kas_input_invalid")
		return
	}
	tx, err := h.DB.Begin(r.Context())
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	defer tx.Rollback(r.Context())
	var nominal int64
	var st, jenis, periode, kepala string
	err = tx.QueryRow(r.Context(), `SELECT t.nominal, t.status, j.nama, t.periode, coalesce(p.nama,k.no_kk)
		FROM iuran_tagihan t JOIN iuran_jenis j ON j.id=t.jenis_id JOIN keluarga k ON k.id=t.keluarga_id
		LEFT JOIN penduduk p ON p.id=k.kepala_penduduk_id WHERE t.id=$1 FOR UPDATE OF t`, id).Scan(&nominal, &st, &jenis, &periode, &kepala)
	if errors.Is(err, pgx.ErrNoRows) {
		httpx.Err(w, r, 404, "tagihan_not_found")
		return
	}
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	if st == "lunas" {
		httpx.Err(w, r, 409, "tagihan_already_paid")
		return
	}
	jumlah := nominal
	if in.Jumlah > 0 {
		jumlah = in.Jumlah
	}
	if jumlah <= 0 {
		httpx.Err(w, r, 422, "kas_input_invalid")
		return
	}
	var tid int64
	err = tx.QueryRow(r.Context(), `INSERT INTO kas_transaksi(tanggal,jenis,kategori,jumlah,pihak,keterangan,tagihan_id,dibuat_oleh)
		VALUES($1,'masuk',$2,$3,$4,$5,$6,$7) RETURNING id`,
		in.Tanggal, "Iuran "+jenis, jumlah, kepala, "Iuran "+jenis+" "+periode, id, auth.From(r.Context()).UserID).Scan(&tid)
	if err == nil {
		_, err = tx.Exec(r.Context(), "UPDATE iuran_tagihan SET status='lunas', transaksi_id=$2, tanggal_bayar=$3, nominal=$4 WHERE id=$1", id, tid, in.Tanggal, jumlah)
	}
	if err == nil {
		err = tx.Commit(r.Context())
	}
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	httpx.JSON(w, 200, map[string]any{"transaksi_id": tid})
}
