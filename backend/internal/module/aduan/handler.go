package aduan

import (
	"errors"
	"fmt"
	"github.com/erakependudukan/backend/internal/tenant"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/erakependudukan/backend/internal/app"
	"github.com/erakependudukan/backend/internal/auth"
	"github.com/erakependudukan/backend/internal/httpx"
	"github.com/jackc/pgx/v5"
)

var (
	statuses  = map[string]bool{"baru": true, "diverifikasi": true, "diproses": true, "dijadwalkan": true, "selesai": true, "ditolak": true}
	kategoris = map[string]bool{"jalan": true, "penerangan": true, "kebersihan": true, "keamanan": true, "air": true, "fasilitas": true, "lainnya": true}
)

const (
	maxFoto    = 2 << 20
	maxFotoPer = 6
)

var fotoTypes = map[string]bool{"image/jpeg": true, "image/png": true, "image/webp": true}

func tglOK(s string) bool { _, err := time.Parse("2006-01-02", s); return err == nil }

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	page, _ := strconv.Atoi(q.Get("page"))
	if page < 1 {
		page = 1
	}
	const size = 20
	status, kategori := q.Get("status"), q.Get("kategori")
	if !statuses[status] {
		status = ""
	}
	if !kategoris[kategori] {
		kategori = ""
	}
	cari := "%" + strings.TrimSpace(q.Get("cari")) + "%"
	const from = ` FROM aduan a WHERE ($1='' OR a.status=$1) AND ($2='' OR a.kategori=$2)
		AND (a.nomor ILIKE $3 OR a.judul ILIKE $3 OR coalesce(a.pelapor_nama,'') ILIKE $3)`
	var total int
	h.DB.QueryRow(r.Context(), "SELECT count(*)"+from, status, kategori, cari).Scan(&total)
	rows, err := h.DB.Query(r.Context(), `SELECT a.id, a.nomor, a.jenis, a.kategori, a.judul, a.status, a.prioritas, a.created_at::date::text,
		coalesce(a.jadwal::text,''), coalesce(a.lokasi,''), CASE WHEN a.anonim THEN '' ELSE coalesce(a.pelapor_nama,'') END,
		(a.status NOT IN ('selesai','ditolak') AND a.created_at < now() - interval '7 days')`+from+`
		ORDER BY (a.status IN ('selesai','ditolak')), (a.prioritas='mendesak') DESC, a.id DESC LIMIT $4 OFFSET $5`, status, kategori, cari, size, (page-1)*size)
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	defer rows.Close()
	data := []map[string]any{}
	for rows.Next() {
		var id int64
		var nomor, jenis, kat, judul, st, pri, tgl, jadwal, lokasi, pelapor string
		var telat bool
		if err := rows.Scan(&id, &nomor, &jenis, &kat, &judul, &st, &pri, &tgl, &jadwal, &lokasi, &pelapor, &telat); err != nil {
			httpx.Err(w, r, 500, "internal_error")
			return
		}
		data = append(data, map[string]any{"id": id, "nomor": nomor, "jenis": jenis, "kategori": kat, "judul": judul, "status": st,
			"prioritas": pri, "tanggal": tgl, "jadwal": jadwal, "lokasi": lokasi, "pelapor": pelapor, "terlambat": telat})
	}
	rows.Close()
	// Hitungan per status (untuk dashboard; tidak terpengaruh filter).
	per := map[string]int{}
	var rata *float64
	if sr, err := h.DB.Query(r.Context(), "SELECT status, count(*) FROM aduan GROUP BY 1"); err == nil {
		for sr.Next() {
			var s string
			var n int
			if sr.Scan(&s, &n) == nil {
				per[s] = n
			}
		}
		sr.Close()
	}
	h.DB.QueryRow(r.Context(), "SELECT avg(extract(epoch FROM selesai_at - created_at)/86400) FROM aduan WHERE status='selesai' AND selesai_at IS NOT NULL").Scan(&rata)
	httpx.JSON(w, 200, map[string]any{"data": data, "total": total, "page": page, "size": size, "per_status": per, "rata_hari_selesai": rata})
}

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	id, ok := app.IDParam(r, "id")
	if !ok {
		httpx.Err(w, r, 400, "invalid_id")
		return
	}
	var (
		nomor, jenis, kat, judul, desk, lokasi, pri, st, jadwal, petugas, pnama, kontak, wilayah string
		anonim                                                                                   bool
		wid                                                                                      *int
		pid                                                                                      *int64
		dibuat, selesai                                                                          string
	)
	err := h.DB.QueryRow(r.Context(), `SELECT a.nomor, a.jenis, a.kategori, a.judul, a.deskripsi, coalesce(a.lokasi,''), a.prioritas, a.status,
		coalesce(a.jadwal::text,''), coalesce(a.petugas,''), coalesce(a.pelapor_nama,''), coalesce(a.kontak,''), a.anonim, a.wilayah_id,
		coalesce((SELECT w.nama FROM wilayah w WHERE w.id=a.wilayah_id),''), a.penduduk_id, a.created_at::text, coalesce(a.selesai_at::text,'')
		FROM aduan a WHERE a.id=$1`, id).Scan(&nomor, &jenis, &kat, &judul, &desk, &lokasi, &pri, &st, &jadwal, &petugas, &pnama, &kontak, &anonim, &wid, &wilayah, &pid, &dibuat, &selesai)
	if errors.Is(err, pgx.ErrNoRows) {
		httpx.Err(w, r, 404, "aduan_not_found")
		return
	}
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	riwayat := []map[string]any{}
	if rr, err := h.DB.Query(r.Context(), `SELECT rw.status, coalesce(rw.catatan,''), coalesce(u.nama,''), rw.created_at::text
		FROM aduan_riwayat rw LEFT JOIN users u ON u.id=rw.oleh WHERE rw.aduan_id=$1 ORDER BY rw.id`, id); err == nil {
		for rr.Next() {
			var s, c, o, t string
			if rr.Scan(&s, &c, &o, &t) == nil {
				riwayat = append(riwayat, map[string]any{"status": s, "catatan": c, "oleh": o, "waktu": t})
			}
		}
		rr.Close()
	}
	fotos := []map[string]any{}
	if fr, err := h.DB.Query(r.Context(), "SELECT id, tahap FROM aduan_foto WHERE aduan_id=$1 ORDER BY id", id); err == nil {
		for fr.Next() {
			var fid int64
			var tahap string
			if fr.Scan(&fid, &tahap) == nil {
				fotos = append(fotos, map[string]any{"id": fid, "tahap": tahap})
			}
		}
		fr.Close()
	}
	httpx.JSON(w, 200, map[string]any{"id": id, "nomor": nomor, "jenis": jenis, "kategori": kat, "judul": judul, "deskripsi": desk,
		"lokasi": lokasi, "prioritas": pri, "status": st, "jadwal": jadwal, "petugas": petugas, "pelapor_nama": pnama, "kontak": kontak,
		"anonim": anonim, "wilayah_id": wid, "wilayah": wilayah, "penduduk_id": pid, "dibuat": dibuat, "selesai": selesai,
		"riwayat": riwayat, "foto": fotos})
}

type createIn struct {
	Jenis       string `json:"jenis"`
	Kategori    string `json:"kategori"`
	Judul       string `json:"judul"`
	Deskripsi   string `json:"deskripsi"`
	Lokasi      string `json:"lokasi"`
	WilayahID   int    `json:"wilayah_id"`
	Prioritas   string `json:"prioritas"`
	PendudukID  int64  `json:"penduduk_id"`
	PelaporNama string `json:"pelapor_nama"`
	Kontak      string `json:"kontak"`
	Anonim      bool   `json:"anonim"`
}

func (in *createIn) valid() bool {
	in.Judul, in.Deskripsi, in.Lokasi = strings.TrimSpace(in.Judul), strings.TrimSpace(in.Deskripsi), strings.TrimSpace(in.Lokasi)
	in.PelaporNama, in.Kontak = strings.TrimSpace(in.PelaporNama), strings.TrimSpace(in.Kontak)
	if in.Jenis == "" {
		in.Jenis = "pengaduan"
	}
	if in.Prioritas == "" {
		in.Prioritas = "normal"
	}
	return (in.Jenis == "pengaduan" || in.Jenis == "aspirasi") && kategoris[in.Kategori] && (in.Prioritas == "normal" || in.Prioritas == "mendesak") &&
		in.Judul != "" && len([]rune(in.Judul)) <= 150 && in.Deskripsi != "" && len([]rune(in.Deskripsi)) <= 3000 &&
		len([]rune(in.Lokasi)) <= 200 && len([]rune(in.PelaporNama)) <= 120 && len([]rune(in.Kontak)) <= 40
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var in createIn
	if httpx.Decode(r, &in) != nil || !in.valid() {
		httpx.Err(w, r, 422, "aduan_input_invalid")
		return
	}
	tx, err := h.DB.Begin(r.Context())
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	defer tx.Rollback(r.Context())
	var wil *int
	if in.WilayahID > 0 {
		wil = &in.WilayahID
	}
	var pen *int64
	pnama := in.PelaporNama
	if in.PendudukID > 0 {
		var nm string
		if tx.QueryRow(r.Context(), "SELECT nama FROM penduduk WHERE id=$1", in.PendudukID).Scan(&nm) != nil {
			httpx.Err(w, r, 422, "penduduk_not_found")
			return
		}
		pen = &in.PendudukID
		if pnama == "" {
			pnama = nm
		}
	}
	tahun := tenant.Now(r.Context()).Year()
	var urut int
	if err = tx.QueryRow(r.Context(), `INSERT INTO aduan_counter(tahun,terakhir) VALUES($1,1)
		ON CONFLICT (desa_id, tahun) DO UPDATE SET terakhir = aduan_counter.terakhir + 1 RETURNING terakhir`, tahun).Scan(&urut); err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	nomor := fmt.Sprintf("WDL-%d-%04d", tahun, urut)
	uid := auth.From(r.Context()).UserID
	var id int64
	err = tx.QueryRow(r.Context(), `INSERT INTO aduan(nomor,jenis,kategori,judul,deskripsi,lokasi,wilayah_id,prioritas,penduduk_id,pelapor_nama,kontak,anonim,dibuat_oleh)
		VALUES($1,$2,$3,$4,$5,nullif($6,''),$7,$8,$9,nullif($10,''),nullif($11,''),$12,$13) RETURNING id`,
		nomor, in.Jenis, in.Kategori, in.Judul, in.Deskripsi, in.Lokasi, wil, in.Prioritas, pen, pnama, in.Kontak, in.Anonim, uid).Scan(&id)
	if err == nil {
		_, err = tx.Exec(r.Context(), "INSERT INTO aduan_riwayat(aduan_id,status,catatan,oleh) VALUES($1,'baru','Laporan diterima',$2)", id, uid)
	}
	if err == nil {
		err = tx.Commit(r.Context())
	}
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	httpx.JSON(w, 201, map[string]any{"id": id, "nomor": nomor})
}

type statusIn struct {
	Status  string `json:"status"`
	Catatan string `json:"catatan"`
	Jadwal  string `json:"jadwal"`
	Petugas string `json:"petugas"`
}

// UbahStatus mengubah status + mencatat tanggapan ke riwayat (timeline yang dilihat warga).
func (h *Handler) UbahStatus(w http.ResponseWriter, r *http.Request) {
	id, ok := app.IDParam(r, "id")
	var in statusIn
	if !ok || httpx.Decode(r, &in) != nil || !statuses[in.Status] {
		httpx.Err(w, r, 422, "aduan_status_invalid")
		return
	}
	in.Catatan, in.Petugas = strings.TrimSpace(in.Catatan), strings.TrimSpace(in.Petugas)
	if len([]rune(in.Catatan)) > 1000 || len([]rune(in.Petugas)) > 120 {
		httpx.Err(w, r, 422, "aduan_status_invalid")
		return
	}
	if in.Status == "ditolak" && in.Catatan == "" {
		httpx.Err(w, r, 422, "aduan_reject_reason_required")
		return
	}
	if in.Status == "dijadwalkan" && !tglOK(in.Jadwal) {
		httpx.Err(w, r, 422, "aduan_schedule_required")
		return
	}
	tx, err := h.DB.Begin(r.Context())
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	defer tx.Rollback(r.Context())
	var cur string
	if err = tx.QueryRow(r.Context(), "SELECT status FROM aduan WHERE id=$1 FOR UPDATE", id).Scan(&cur); err != nil {
		httpx.Err(w, r, 404, "aduan_not_found")
		return
	}
	var jadwal any
	if tglOK(in.Jadwal) {
		jadwal = in.Jadwal
	}
	_, err = tx.Exec(r.Context(), `UPDATE aduan SET status=$2, jadwal=coalesce($3::date, CASE WHEN $2='dijadwalkan' THEN jadwal END),
		petugas=coalesce(nullif($4,''), petugas), updated_at=now(),
		selesai_at = CASE WHEN $2='selesai' THEN now() ELSE NULL END WHERE id=$1`, id, in.Status, jadwal, in.Petugas)
	if err == nil {
		_, err = tx.Exec(r.Context(), "INSERT INTO aduan_riwayat(aduan_id,status,catatan,oleh) VALUES($1,$2,nullif($3,''),$4)",
			id, in.Status, in.Catatan, auth.From(r.Context()).UserID)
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

// ---------------------------------------------------------------- foto

func (h *Handler) GetFoto(w http.ResponseWriter, r *http.Request) {
	aid, ok1 := app.IDParam(r, "id")
	fid, ok2 := app.IDParam(r, "fid")
	if !ok1 || !ok2 {
		httpx.Err(w, r, 400, "invalid_id")
		return
	}
	var tipe string
	var data []byte
	err := h.DB.QueryRow(r.Context(), "SELECT tipe, data FROM aduan_foto WHERE id=$1 AND aduan_id=$2", fid, aid).Scan(&tipe, &data)
	if errors.Is(err, pgx.ErrNoRows) {
		httpx.Err(w, r, 404, "aduan_not_found")
		return
	}
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	w.Header().Set("Content-Type", tipe)
	w.Header().Set("Cache-Control", "private, max-age=3600")
	w.Write(data)
}

// AddFoto: badan = gambar mentah; ?tahap=bukti untuk foto bukti penanganan.
func (h *Handler) AddFoto(w http.ResponseWriter, r *http.Request) {
	aid, ok := app.IDParam(r, "id")
	if !ok {
		httpx.Err(w, r, 400, "invalid_id")
		return
	}
	tahap := r.URL.Query().Get("tahap")
	if tahap != "bukti" {
		tahap = "laporan"
	}
	data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxFoto+1))
	if err != nil || len(data) == 0 || len(data) > maxFoto {
		httpx.Err(w, r, 422, "bad_request")
		return
	}
	tipe := http.DetectContentType(data)
	if !fotoTypes[tipe] {
		httpx.Err(w, r, 422, "bad_request")
		return
	}
	tx, err := h.DB.Begin(r.Context())
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	defer tx.Rollback(r.Context())
	var one int
	if tx.QueryRow(r.Context(), "SELECT 1 FROM aduan WHERE id=$1 FOR UPDATE", aid).Scan(&one) != nil {
		httpx.Err(w, r, 404, "aduan_not_found")
		return
	}
	var n int
	tx.QueryRow(r.Context(), "SELECT count(*) FROM aduan_foto WHERE aduan_id=$1 AND tahap=$2", aid, tahap).Scan(&n)
	if n >= maxFotoPer {
		httpx.ErrP(w, r, 422, "aduan_foto_limit", map[string]string{"max": strconv.Itoa(maxFotoPer)})
		return
	}
	var fid int64
	if err = tx.QueryRow(r.Context(), "INSERT INTO aduan_foto(aduan_id,tahap,tipe,data) VALUES($1,$2,$3,$4) RETURNING id", aid, tahap, tipe, data).Scan(&fid); err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	if err = tx.Commit(r.Context()); err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	httpx.JSON(w, 201, map[string]any{"id": fid})
}

func (h *Handler) DeleteFoto(w http.ResponseWriter, r *http.Request) {
	aid, ok1 := app.IDParam(r, "id")
	fid, ok2 := app.IDParam(r, "fid")
	if !ok1 || !ok2 {
		httpx.Err(w, r, 400, "invalid_id")
		return
	}
	if _, err := h.DB.Exec(r.Context(), "DELETE FROM aduan_foto WHERE id=$1 AND aduan_id=$2", fid, aid); err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
