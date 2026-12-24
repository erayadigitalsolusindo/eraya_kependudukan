package mutasi

import (
	"encoding/json"
	"github.com/erakependudukan/backend/internal/tenant"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/erakependudukan/backend/internal/app"
	"github.com/erakependudukan/backend/internal/auth"
	"github.com/erakependudukan/backend/internal/domain"
	"github.com/erakependudukan/backend/internal/httpx"
	"github.com/jackc/pgx/v5"
)

var statusDariKode = map[int]string{domain.PMati: "mati", domain.PPindahKeluar: "pindah", domain.PHilang: "hilang", domain.PPergi: "pergi"}
var kodeKeluargaDariKode = map[int]int{domain.PMati: domain.PKKepalaMati, domain.PPindahKeluar: domain.PKKepalaPindah, domain.PHilang: domain.PKKepalaHilang, domain.PPergi: domain.PKKepalaHilang}

// Kunci detail yang diizinkan per peristiwa (mencegah data liar masuk ke jsonb).
var detailKeys = map[int][]string{
	domain.PLahir:        {"tempat_dilahirkan", "jenis_kelahiran", "kelahiran_anak_ke", "penolong_kelahiran", "berat_lahir", "panjang_lahir"},
	domain.PMati:         {"meninggal_di", "jam_mati", "sebab", "penolong_mati", "akta_mati"},
	domain.PPindahKeluar: {"alamat_tujuan", "ref_pindah"},
	domain.PPindahMasuk:  {"alamat_asal", "maksud_tujuan_kedatangan"},
	domain.PHilang:       {},
	domain.PPergi:        {"alamat_tujuan"},
}

func bersihDetail(kode int, in map[string]any) []byte {
	out := map[string]any{}
	for _, k := range detailKeys[kode] {
		if v, ok := in[k]; ok && v != nil && v != "" {
			out[k] = v
		}
	}
	b, _ := json.Marshal(out)
	return b
}

// parseTgl memvalidasi YYYY-MM-DD dan menolak tanggal di masa depan.
func parseTgl(s string) (string, bool) {
	t, err := time.Parse("2006-01-02", s)
	if err != nil || t.After(time.Now().Add(24*time.Hour)) {
		return "", false
	}
	return s, true
}

type masukIn struct {
	Jenis        string         `json:"jenis"` // lahir | pindah_masuk
	NIK          string         `json:"nik"`
	Nama         string         `json:"nama"`
	JenisKelamin string         `json:"jenis_kelamin"`
	TempatLahir  string         `json:"tempat_lahir"`
	TanggalLahir string         `json:"tanggal_lahir"`
	Alamat       string         `json:"alamat"`
	NamaAyah     string         `json:"nama_ayah"`
	NamaIbu      string         `json:"nama_ibu"`
	TglPeristiwa string         `json:"tgl_peristiwa"`
	TglLapor     string         `json:"tgl_lapor"`
	Catatan      string         `json:"catatan"`
	KeluargaID   int64          `json:"keluarga_id"`
	HubunganKel  int            `json:"hubungan_keluarga"`
	Detail       map[string]any `json:"detail"`
}

// MutasiMasuk mencatat penduduk baru: kelahiran atau pindah masuk.
func (h *Handler) Masuk(w http.ResponseWriter, r *http.Request) {
	var in masukIn
	if httpx.Decode(r, &in) != nil {
		httpx.Err(w, r, 400, "bad_request")
		return
	}
	kode := domain.PLahir
	status := "tetap"
	if in.Jenis == "pindah_masuk" {
		kode = domain.PPindahMasuk
	} else if in.Jenis != "lahir" {
		httpx.Err(w, r, 422, "invalid_masuk_kind")
		return
	}
	in.Nama = strings.TrimSpace(in.Nama)
	if !domain.ReDigits16.MatchString(in.NIK) || in.Nama == "" || (in.JenisKelamin != "L" && in.JenisKelamin != "P") {
		httpx.Err(w, r, 422, "penduduk_input_invalid")
		return
	}
	if _, ok := parseTgl(in.TanggalLahir); !ok {
		httpx.Err(w, r, 422, "invalid_birth_date")
		return
	}
	if in.TglPeristiwa == "" {
		in.TglPeristiwa = in.TanggalLahir
		if kode == domain.PPindahMasuk {
			in.TglPeristiwa = tenant.Today(r.Context())
		}
	}
	if _, ok := parseTgl(in.TglPeristiwa); !ok {
		httpx.Err(w, r, 422, "invalid_event_date")
		return
	}
	if in.TglLapor == "" {
		in.TglLapor = tenant.Today(r.Context())
	} else if _, ok := parseTgl(in.TglLapor); !ok {
		httpx.Err(w, r, 422, "invalid_report_date")
		return
	}
	if in.KeluargaID != 0 && (in.HubunganKel < 2 || in.HubunganKel > 11) {
		httpx.Err(w, r, 422, "shdk_required")
		return
	}

	uid := auth.From(r.Context()).UserID
	tx, err := h.DB.Begin(r.Context())
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	defer tx.Rollback(r.Context())

	var wid *int
	var noKK *string
	if in.KeluargaID != 0 {
		var w2 int
		var nk string
		if err = tx.QueryRow(r.Context(), "SELECT wilayah_id, no_kk FROM keluarga WHERE id=$1 FOR UPDATE", in.KeluargaID).Scan(&w2, &nk); err != nil {
			httpx.Err(w, r, 422, "keluarga_not_found")
			return
		}
		wid, noKK = &w2, &nk
	}
	var kel *int64
	var shdk *int
	if in.KeluargaID != 0 {
		kel, shdk = &in.KeluargaID, &in.HubunganKel
	}
	var pid int64
	err = tx.QueryRow(r.Context(), `INSERT INTO penduduk(nik,nama,jenis_kelamin,tempat_lahir,tanggal_lahir,alamat,
		keluarga_id,hubungan_keluarga,wilayah_id,status_tinggal,created_by)
		VALUES($1,$2,$3,nullif($4,''),$5,nullif($6,''),$7,$8,$9,$10,$11) RETURNING id`,
		in.NIK, in.Nama, in.JenisKelamin, in.TempatLahir, in.TanggalLahir, in.Alamat, kel, shdk, wid, status, uid).Scan(&pid)
	if app.IsUnique(err) {
		httpx.Err(w, r, 409, "nik_taken")
		return
	}
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	if _, err = tx.Exec(r.Context(), "INSERT INTO penduduk_detail(penduduk_id,nama_ayah,nama_ibu) VALUES($1,nullif($2,''),nullif($3,''))", pid, in.NamaAyah, in.NamaIbu); err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	var lid int64
	if err = tx.QueryRow(r.Context(), `INSERT INTO log_penduduk(penduduk_id,kode_peristiwa,tgl_peristiwa,tgl_lapor,no_kk,detail,catatan,created_by)
		VALUES($1,$2,$3,$4,$5,$6,nullif($7,''),$8) RETURNING id`, pid, kode, in.TglPeristiwa, in.TglLapor, noKK, bersihDetail(kode, in.Detail), in.Catatan, uid).Scan(&lid); err != nil {
		httpx.Err(w, r, 500, "log_failed")
		return
	}
	if in.KeluargaID != 0 {
		if _, err = tx.Exec(r.Context(), `INSERT INTO log_keluarga(keluarga_id,kode_peristiwa,tgl_peristiwa,penduduk_id,log_penduduk_id,created_by)
			VALUES($1,$2,$3,$4,$5,$6)`, in.KeluargaID, domain.PKAnggotaMasuk, in.TglPeristiwa, pid, lid, uid); err != nil {
			httpx.Err(w, r, 500, "internal_error")
			return
		}
	}
	if err = tx.Commit(r.Context()); err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	httpx.JSON(w, 201, map[string]any{"id": pid, "log_id": lid})
}

type statusIn struct {
	PendudukID   int64          `json:"penduduk_id"`
	Kode         int            `json:"kode_peristiwa"`
	TglPeristiwa string         `json:"tgl_peristiwa"`
	TglLapor     string         `json:"tgl_lapor"`
	Catatan      string         `json:"catatan"`
	Detail       map[string]any `json:"detail"`
}

// MutasiStatus mencatat mati / pindah keluar / hilang / tidak tetap pergi bagi penduduk hidup.
func (h *Handler) Status(w http.ResponseWriter, r *http.Request) {
	var in statusIn
	if httpx.Decode(r, &in) != nil || in.PendudukID == 0 {
		httpx.Err(w, r, 400, "bad_request")
		return
	}
	st, ok := statusDariKode[in.Kode]
	if !ok {
		httpx.Err(w, r, 422, "invalid_event_kind")
		return
	}
	if _, ok := parseTgl(in.TglPeristiwa); !ok {
		httpx.Err(w, r, 422, "invalid_event_date")
		return
	}
	if in.TglLapor == "" {
		in.TglLapor = tenant.Today(r.Context())
	} else if _, ok := parseTgl(in.TglLapor); !ok {
		httpx.Err(w, r, 422, "invalid_report_date")
		return
	}
	uid := auth.From(r.Context()).UserID
	tx, err := h.DB.Begin(r.Context())
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	defer tx.Rollback(r.Context())

	var cur string
	var lahir string
	var kel *int64
	var shdk *int
	if err = tx.QueryRow(r.Context(), "SELECT status_dasar::text, tanggal_lahir::text, keluarga_id, hubungan_keluarga FROM penduduk WHERE id=$1 FOR UPDATE", in.PendudukID).Scan(&cur, &lahir, &kel, &shdk); err != nil {
		httpx.Err(w, r, 404, "penduduk_not_found")
		return
	}
	if cur != "hidup" {
		httpx.ErrP(w, r, 409, "already_status", map[string]string{"status": cur})
		return
	}
	if in.TglPeristiwa < lahir {
		httpx.Err(w, r, 422, "event_before_birth")
		return
	}
	var noKK *string
	if kel != nil {
		tx.QueryRow(r.Context(), "SELECT no_kk FROM keluarga WHERE id=$1", *kel).Scan(&noKK)
	}
	var lid int64
	err = tx.QueryRow(r.Context(), `INSERT INTO log_penduduk(penduduk_id,kode_peristiwa,tgl_peristiwa,tgl_lapor,no_kk,detail,catatan,created_by)
		VALUES($1,$2,$3,$4,$5,$6,nullif($7,''),$8) RETURNING id`, in.PendudukID, in.Kode, in.TglPeristiwa, in.TglLapor, noKK, bersihDetail(in.Kode, in.Detail), in.Catatan, uid).Scan(&lid)
	if app.IsUnique(err) {
		httpx.Err(w, r, 409, "event_duplicate")
		return
	}
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	if _, err = tx.Exec(r.Context(), "UPDATE penduduk SET status_dasar=$1::status_dasar, updated_at=now() WHERE id=$2", st, in.PendudukID); err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	if kel != nil && shdk != nil && *shdk == domain.SHDKKepala {
		if _, err = tx.Exec(r.Context(), `INSERT INTO log_keluarga(keluarga_id,kode_peristiwa,tgl_peristiwa,penduduk_id,log_penduduk_id,created_by)
			VALUES($1,$2,$3,$4,$5,$6)`, *kel, kodeKeluargaDariKode[in.Kode], in.TglPeristiwa, in.PendudukID, lid, uid); err != nil {
			httpx.Err(w, r, 500, "internal_error")
			return
		}
	}
	if err = tx.Commit(r.Context()); err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	httpx.JSON(w, 201, map[string]any{"log_id": lid})
}

// MutasiBatal mengembalikan penduduk non-hidup menjadi hidup (koreksi salah catat).
// Log peristiwa terakhir yang menyebabkan status dihapus dan jejaknya ditulis ke audit_log.
func (h *Handler) Batal(w http.ResponseWriter, r *http.Request) {
	pid, ok := app.IDParam(r, "pid")
	if !ok {
		httpx.Err(w, r, 400, "invalid_id")
		return
	}
	uid := auth.From(r.Context()).UserID
	tx, err := h.DB.Begin(r.Context())
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	defer tx.Rollback(r.Context())
	var cur string
	if err = tx.QueryRow(r.Context(), "SELECT status_dasar::text FROM penduduk WHERE id=$1 FOR UPDATE", pid).Scan(&cur); err != nil {
		httpx.Err(w, r, 404, "penduduk_not_found")
		return
	}
	if cur == "hidup" {
		httpx.Err(w, r, 409, "already_alive")
		return
	}
	var lid int64
	var kode int
	var tgl time.Time
	var snap []byte
	err = tx.QueryRow(r.Context(), `SELECT id, kode_peristiwa, tgl_peristiwa, to_jsonb(log_penduduk) FROM log_penduduk
		WHERE penduduk_id=$1 AND kode_peristiwa IN (2,3,4,6) ORDER BY tgl_peristiwa DESC, id DESC LIMIT 1`, pid).Scan(&lid, &kode, &tgl, &snap)
	if err != nil && err != pgx.ErrNoRows {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	if err == nil {
		tx.Exec(r.Context(), "DELETE FROM log_keluarga WHERE log_penduduk_id=$1", lid)
		tx.Exec(r.Context(), "DELETE FROM log_penduduk WHERE id=$1 AND tgl_peristiwa=$2", lid, tgl)
		tx.Exec(r.Context(), "INSERT INTO audit_log(user_id,aksi,entitas,entitas_id,data) VALUES($1,'batal_peristiwa','penduduk',$2,$3)", uid, strconv.FormatInt(pid, 10), snap)
	}
	if _, err = tx.Exec(r.Context(), "UPDATE penduduk SET status_dasar='hidup', updated_at=now() WHERE id=$1", pid); err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	if err = tx.Commit(r.Context()); err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// MutasiList: log peristiwa dengan filter kode, rentang tanggal, dan pencarian nama/NIK.
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	page, _ := strconv.Atoi(q.Get("page"))
	if page < 1 {
		page = 1
	}
	const size = 20
	kode, _ := strconv.Atoi(q.Get("kode"))
	var dari, sampai any
	if v, ok := parseTglAny(q.Get("dari")); ok {
		dari = v
	}
	if v, ok := parseTglAny(q.Get("sampai")); ok {
		sampai = v
	}
	cari := "%" + q.Get("cari") + "%"
	const from = `FROM log_penduduk l JOIN penduduk p ON p.id=l.penduduk_id
		WHERE ($1=0 OR l.kode_peristiwa=$1) AND ($2::date IS NULL OR l.tgl_peristiwa>=$2::date) AND ($3::date IS NULL OR l.tgl_peristiwa<=$3::date)
		AND (p.nama ILIKE $4 OR p.nik LIKE $4)`
	var total int
	h.DB.QueryRow(r.Context(), "SELECT count(*) "+from, kode, dari, sampai, cari).Scan(&total)
	rows, err := h.DB.Query(r.Context(), `SELECT l.id, l.penduduk_id, p.nik, p.nama, l.kode_peristiwa, l.tgl_peristiwa::text, l.tgl_lapor::text,
		coalesce(l.no_kk,''), l.detail, coalesce(l.catatan,''), p.status_dasar::text `+from+`
		ORDER BY l.tgl_peristiwa DESC, l.id DESC LIMIT $5 OFFSET $6`, kode, dari, sampai, cari, size, (page-1)*size)
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	defer rows.Close()
	data := []map[string]any{}
	for rows.Next() {
		var id, pid int64
		var k int
		var nik, nama, tgl, lapor, noKK, catatan, sd string
		var detail json.RawMessage
		if err := rows.Scan(&id, &pid, &nik, &nama, &k, &tgl, &lapor, &noKK, &detail, &catatan, &sd); err != nil {
			httpx.Err(w, r, 500, "internal_error")
			return
		}
		data = append(data, map[string]any{"id": id, "penduduk_id": pid, "nik": nik, "nama": nama, "kode_peristiwa": k,
			"tgl_peristiwa": tgl, "tgl_lapor": lapor, "no_kk": noKK, "detail": detail, "catatan": catatan, "status_dasar": sd})
	}
	httpx.JSON(w, 200, map[string]any{"data": data, "total": total, "page": page, "size": size})
}

func parseTglAny(s string) (string, bool) {
	if _, err := time.Parse("2006-01-02", s); err != nil {
		return "", false
	}
	return s, true
}
