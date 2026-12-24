package surat

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/erakependudukan/backend/internal/crypt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// querier: pool maupun transaksi.
type querier interface {
	Query(context.Context, string, ...any) (pgx.Rows, error)
	QueryRow(context.Context, string, ...any) pgx.Row
}

type isianDef struct {
	Kode  string `json:"kode"`
	Label string `json:"label"`
	Tipe  string `json:"tipe"` // text | textarea | date | number
	Wajib bool   `json:"wajib"`
}

type tplRow struct {
	ID            int64
	Bawaan        bool
	Kode, Nama    string
	Bahasa        string
	HTML          string
	Isian         []isianDef
	Orientasi     string
	Ukuran        string
	Atas, Kanan   int
	Bawah, Kiri   int
	FormatNomor   string
	NomorPerJenis bool
	Aktif         bool
	UpdatedAt     time.Time
	BawaanID      *int64 // versi desa dari template bawaan ini (menggantikannya di desa tsb); nil = bukan versi desa
}

func (t tplRow) layout() layout {
	return layout{Bahasa: t.Bahasa, Ukuran: t.Ukuran, Orientasi: t.Orientasi, Atas: t.Atas, Kanan: t.Kanan, Bawah: t.Bawah, Kiri: t.Kiri}
}

const tplCols = `id, desa_id IS NULL, kode, nama, bahasa, html, isian, orientasi, ukuran, margin_atas, margin_kanan, margin_bawah, margin_kiri,
	format_nomor, nomor_per_jenis, aktif, updated_at, bawaan_id`

func scanTpl(row pgx.Row) (*tplRow, error) {
	var t tplRow
	var isian []byte
	if err := row.Scan(&t.ID, &t.Bawaan, &t.Kode, &t.Nama, &t.Bahasa, &t.HTML, &isian, &t.Orientasi, &t.Ukuran, &t.Atas, &t.Kanan, &t.Bawah, &t.Kiri,
		&t.FormatNomor, &t.NomorPerJenis, &t.Aktif, &t.UpdatedAt, &t.BawaanID); err != nil {
		return nil, err
	}
	if err := json.Unmarshal(isian, &t.Isian); err != nil {
		return nil, err
	}
	return &t, nil
}

func loadTemplate(ctx context.Context, q querier, id int64) (*tplRow, error) {
	return scanTpl(q.QueryRow(ctx, "SELECT "+tplCols+" FROM surat_template WHERE id=$1", id))
}

func loadProfil(ctx context.Context, q querier, desaID int) (desaProfil, error) {
	var p desaProfil
	err := q.QueryRow(ctx, `SELECT nama_desa, coalesce(kode_desa,''), coalesce(kecamatan,''), coalesce(kabupaten,''), coalesce(provinsi,''),
		coalesce(alamat_kantor,''), coalesce(telepon,''), coalesce(email,'') FROM desa WHERE id=$1`, desaID).
		Scan(&p.NamaDesa, &p.KodeDesa, &p.Kecamatan, &p.Kabupaten, &p.Provinsi, &p.AlamatKantor, &p.Telepon, &p.Email)
	return p, err
}

type penandatangan struct{ Nama, Jabatan, NIP string }

// pemohon: data penduduk yang dibutuhkan surat (dibaca di bawah RLS desa aktif).
type pemohon struct {
	ID    int64
	NIK   string
	Nama  string
	Hidup bool
}

func loadPemohon(ctx context.Context, q querier, id int64) (*pemohon, error) {
	var p pemohon
	var sd string
	if err := q.QueryRow(ctx, "SELECT id, nik, nama, status_dasar::text FROM penduduk WHERE id=$1", id).Scan(&p.ID, &p.NIK, &p.Nama, &sd); err != nil {
		return nil, err
	}
	p.Hidup = sd == "hidup"
	return &p, nil
}

// buildValues menyusun nilai seluruh kode isian untuk satu surat. Label referensi mengikuti bahasa template.
func buildValues(ctx context.Context, q querier, t tplRow, pid int64, tanggal time.Time, nomor string, ttd penandatangan, profil desaProfil,
	isian map[string]string) (map[string]string, map[string]bool, error) {
	lang := t.Bahasa
	var (
		nik, nama, jk, tl, alamat              string
		lahir                                  time.Time
		agama, wn, kawin, didik, kerja, goldar int
		wilayahID, keluargaID                  *int64
		namaAyah, namaIbu, telepon             string
		kerjaLain                              string
	)
	err := q.QueryRow(ctx, `SELECT p.nik, p.nama, p.jenis_kelamin::text, coalesce(p.tempat_lahir,''), p.tanggal_lahir, coalesce(p.agama,0), coalesce(p.warga_negara,0),
		coalesce(p.status_kawin,0), coalesce(p.pendidikan,0), coalesce(p.pekerjaan,0), coalesce(p.alamat,''), p.wilayah_id, p.keluarga_id,
		coalesce(d.golongan_darah,0), coalesce(d.nama_ayah,''), coalesce(d.nama_ibu,''), coalesce(d.telepon,''), coalesce(d.pekerjaan_lain,'')
		FROM penduduk p LEFT JOIN penduduk_detail d ON d.penduduk_id=p.id WHERE p.id=$1`, pid).
		Scan(&nik, &nama, &jk, &tl, &lahir, &agama, &wn, &kawin, &didik, &kerja, &alamat, &wilayahID, &keluargaID, &goldar, &namaAyah, &namaIbu, &telepon, &kerjaLain)
	if err != nil {
		return nil, nil, err
	}
	kerjaLabel := refLabel(lang, "pekerjaan", kerja)
	if kerja >= 100 { // pekerjaan tambahan desa yang sudah disetujui
		if err := q.QueryRow(ctx, "SELECT nama FROM pekerjaan_kustom WHERE kode=$1", kerja).Scan(&kerjaLabel); err != nil {
			kerjaLabel = ""
		}
	} else if kerja == 29 && kerjaLain != "" { // usulan belum disetujui: tampilkan keterangannya
		kerjaLabel = kerjaLain
	}
	telepon = crypt.DecryptField(nik, telepon)
	var dusun, rw, rt string
	if wilayahID != nil {
		rows, err := q.Query(ctx, `WITH RECURSIVE a AS (
				SELECT w.id, w.parent_id, w.nama, w.level FROM wilayah w WHERE w.id=$1
				UNION ALL SELECT w.id, w.parent_id, w.nama, w.level FROM wilayah w JOIN a ON w.id=a.parent_id)
			SELECT level, nama FROM a`, *wilayahID)
		if err != nil {
			return nil, nil, err
		}
		for rows.Next() {
			var lvl int
			var nm string
			rows.Scan(&lvl, &nm)
			switch lvl {
			case 1:
				dusun = nm
			case 2:
				rw = nm
			case 3:
				rt = nm
			}
		}
		rows.Close()
	}
	var noKK, kepala string
	if keluargaID != nil {
		q.QueryRow(ctx, `SELECT k.no_kk, coalesce(kp.nama,'') FROM keluarga k LEFT JOIN penduduk kp ON kp.id=k.kepala_penduduk_id WHERE k.id=$1`, *keluargaID).Scan(&noKK, &kepala)
	}
	sexIdx := 1
	if jk == "P" {
		sexIdx = 2
	}
	umur := tanggal.Year() - lahir.Year()
	if tanggal.Month() < lahir.Month() || (tanggal.Month() == lahir.Month() && tanggal.Day() < lahir.Day()) {
		umur--
	}
	tgllahir := longDate(lang, lahir.Year(), int(lahir.Month()), lahir.Day())
	var wil []string
	for _, x := range []string{dusun, rw, rt} {
		if x != "" {
			wil = append(wil, x)
		}
	}
	tempatTgl := strings.TrimSpace(tl + ", " + tgllahir)
	if tl == "" {
		tempatTgl = tgllahir
	}
	v := map[string]string{
		"nama": nama, "nik": nik, "jenis_kelamin": refLabel(lang, "jenis_kelamin", sexIdx), "tempat_lahir": tl, "tanggal_lahir": tgllahir,
		"tempat_tanggal_lahir": tempatTgl, "umur": fmt.Sprint(umur),
		"agama": refLabel(lang, "agama", agama), "warga_negara": refLabel(lang, "warga_negara", wn), "status_kawin": refLabel(lang, "status_kawin", kawin),
		"pendidikan": refLabel(lang, "pendidikan", didik), "pekerjaan": kerjaLabel, "golongan_darah": refLabel(lang, "golongan_darah", goldar),
		"alamat": alamat, "wilayah": strings.Join(wil, ", "), "dusun": dusun, "rw": rw, "rt": rt, "no_kk": noKK, "kepala_keluarga": kepala,
		"nama_ayah": namaAyah, "nama_ibu": namaIbu, "telepon": telepon,

		"nomor_surat": nomor, "tanggal_surat": longDate(lang, tanggal.Year(), int(tanggal.Month()), tanggal.Day()),
		"tahun": fmt.Sprint(tanggal.Year()), "bulan_romawi": romans[tanggal.Month()-1], "kode_surat": t.Kode,

		"kop_surat": kopSurat(lang, profil), "nama_desa": profil.NamaDesa, "kecamatan": profil.Kecamatan, "kabupaten": profil.Kabupaten,
		"provinsi": profil.Provinsi, "alamat_kantor": profil.AlamatKantor, "telepon_desa": profil.Telepon, "email_desa": profil.Email,

		"nama_penandatangan": ttd.Nama, "jabatan_penandatangan": ttd.Jabatan, "nip_penandatangan": ttd.NIP,
	}
	multiline := map[string]bool{}
	for _, d := range t.Isian { // isian kustom template
		val := isian[d.Kode]
		if d.Tipe == "date" && len(val) == 10 {
			if tt, err := time.Parse("2006-01-02", val); err == nil {
				val = longDate(lang, tt.Year(), int(tt.Month()), tt.Day())
			}
		}
		v[d.Kode] = val
		multiline[d.Kode] = d.Tipe == "textarea"
	}
	return v, multiline, nil
}

// bersihIsian hanya menyimpan kode yang didefinisikan template; nilai dipotong 1000 karakter.
func bersihIsian(defs []isianDef, in map[string]string) map[string]string {
	out := map[string]string{}
	for _, d := range defs {
		v := strings.TrimSpace(in[d.Kode])
		if r := []rune(v); len(r) > 1000 {
			v = string(r[:1000])
		}
		if v != "" {
			out[d.Kode] = v
		}
	}
	return out
}

// isianKurang mengembalikan label isian wajib yang belum diisi (kosong bila lengkap).
func isianKurang(defs []isianDef, isian map[string]string) string {
	for _, d := range defs {
		if d.Wajib && strings.TrimSpace(isian[d.Kode]) == "" {
			return d.Label
		}
	}
	return ""
}
