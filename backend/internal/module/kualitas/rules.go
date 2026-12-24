package kualitas

// Tingkat keparahan.
const (
	Error = "error" // hampir pasti salah / merusak laporan
	Warn  = "warn"  // janggal, perlu diperiksa
	Info  = "info"  // belum lengkap
)

// Rule adalah satu aturan deteksi. Cond adalah kondisi SQL pada alias:
//   - Entitas "penduduk": p (penduduk hidup) dan d (penduduk_detail)
//   - Entitas "keluarga": k (keluarga)
//
// Info (opsional) adalah ekspresi teks untuk kolom keterangan pada daftar.
// Kode menjadi kunci label di frontend (`kualitas.rule.<kode>` dan `kualitas.desc.<kode>`).
//
// Catatan: NIK ayah/ibu disimpan terenkripsi sehingga tidak bisa dibandingkan di SQL;
// konsistensi orang tua diperiksa lewat nama dan komposisi KK.
type Rule struct {
	Kode    string
	Tingkat string
	Entitas string
	Cond    string
	Info    string
}

// umur dalam tahun penuh pada penduduk p.
const umur = `date_part('year', age(p.tanggal_lahir))`

const umurInfo = `'umur ' || ` + umur + `::int`

const kkAdaKepala = `EXISTS (SELECT 1 FROM penduduk h WHERE h.keluarga_id=k.id AND h.hubungan_keluarga=1 AND h.status_dasar='hidup')`
const kkAdaAnggota = `EXISTS (SELECT 1 FROM penduduk h WHERE h.keluarga_id=k.id AND h.status_dasar='hidup')`

var Rules = []Rule{
	// ---- penduduk
	{"nik_sementara", Warn, "penduduk", `p.nik LIKE '0%'`, `'NIK ' || p.nik`},
	{"nik_tgl_lahir", Warn, "penduduk", `p.nik NOT LIKE '0%' AND (
		substr(p.nik,7,2)::int <> extract(day FROM p.tanggal_lahir)::int + CASE WHEN p.jenis_kelamin='P' THEN 40 ELSE 0 END
		OR substr(p.nik,9,2)::int <> extract(month FROM p.tanggal_lahir)::int
		OR substr(p.nik,11,2)::int <> extract(year FROM p.tanggal_lahir)::int % 100)`,
		`'lahir ' || p.tanggal_lahir::text`},
	{"ganda_diduga", Warn, "penduduk", `EXISTS (SELECT 1 FROM penduduk q WHERE q.id<>p.id AND q.status_dasar='hidup'
		AND lower(trim(q.nama))=lower(trim(p.nama)) AND q.tanggal_lahir=p.tanggal_lahir AND q.jenis_kelamin=p.jenis_kelamin)`,
		`'lahir ' || p.tanggal_lahir::text`},
	{"tanpa_wilayah", Error, "penduduk", `p.wilayah_id IS NULL`, ``},
	{"tanpa_keluarga", Info, "penduduk", `p.keluarga_id IS NULL`, ``},
	{"umur_tak_wajar", Error, "penduduk", `p.tanggal_lahir < current_date - interval '110 years'`, umurInfo},
	{"kawin_di_bawah_umur", Warn, "penduduk", `p.status_kawin IN (2,3,4) AND ` + umur + ` < 16`, umurInfo},
	{"pendidikan_tak_wajar", Warn, "penduduk", `p.pendidikan IN (5,6,7,8,9,10) AND ` + umur + ` < CASE p.pendidikan
		WHEN 5 THEN 15 WHEN 6 THEN 16 WHEN 7 THEN 19 WHEN 8 THEN 20 WHEN 9 THEN 22 ELSE 25 END`, umurInfo},
	{"anak_bekerja", Warn, "penduduk", `p.pekerjaan IS NOT NULL AND p.pekerjaan NOT IN (1,3) AND ` + umur + ` < 10`, umurInfo},
	{"hamil_tak_wajar", Error, "penduduk", `d.hamil AND (p.jenis_kelamin='L' OR ` + umur + ` < 10 OR ` + umur + ` > 60)`, umurInfo},
	{"kepala_di_bawah_umur", Warn, "penduduk", `p.hubungan_keluarga=1 AND ` + umur + ` < 17`, umurInfo},
	{"anak_tanpa_ortu", Info, "penduduk", umur + ` < 18 AND coalesce(trim(d.nama_ayah),'')='' AND coalesce(trim(d.nama_ibu),'')=''`, umurInfo},
	{"ortu_tak_cocok", Warn, "penduduk", `p.hubungan_keluarga=4
		AND coalesce(trim(d.nama_ayah),'')<>'' AND coalesce(trim(d.nama_ibu),'')<>''
		AND NOT EXISTS (SELECT 1 FROM penduduk q WHERE q.keluarga_id=p.keluarga_id AND q.hubungan_keluarga IN (1,2,3)
			AND lower(trim(q.nama)) IN (lower(trim(d.nama_ayah)), lower(trim(d.nama_ibu))))`,
		`coalesce(d.nama_ayah,'') || ' / ' || coalesce(d.nama_ibu,'')`},

	// ---- keluarga
	{"kk_tanpa_kepala", Error, "keluarga", `NOT ` + kkAdaKepala + ` AND ` + kkAdaAnggota, ``},
	{"kk_beda_wilayah", Error, "keluarga", `EXISTS (SELECT 1 FROM penduduk h WHERE h.keluarga_id=k.id AND h.status_dasar='hidup' AND h.wilayah_id IS DISTINCT FROM k.wilayah_id)`, ``},
	{"kk_suami_ganda", Warn, "keluarga", `(SELECT count(*) FROM penduduk h WHERE h.keluarga_id=k.id AND h.hubungan_keluarga=2 AND h.status_dasar='hidup') > 1`, ``},
	{"kk_anak_lebih_tua", Warn, "keluarga", `EXISTS (SELECT 1 FROM penduduk a JOIN penduduk h ON h.keluarga_id=a.keluarga_id AND h.hubungan_keluarga=1
		WHERE a.keluarga_id=k.id AND a.hubungan_keluarga=4 AND a.status_dasar='hidup' AND a.tanggal_lahir < h.tanggal_lahir + interval '12 years')`, ``},
	{"kk_sementara", Warn, "keluarga", `k.no_kk LIKE '0%'`, `'No. KK ' || k.no_kk`},
	{"kk_kosong", Warn, "keluarga", `NOT ` + kkAdaAnggota, ``},
}

func ruleByKode(kode string) (Rule, bool) {
	for _, r := range Rules {
		if r.Kode == kode {
			return r, true
		}
	}
	return Rule{}, false
}
