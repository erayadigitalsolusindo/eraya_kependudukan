package penduduk

import (
	"bytes"
	"encoding/csv"
	"errors"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/xuri/excelize/v2"
)

const (
	imporMaxBytes = 8 << 20
	imporMaxRows  = 20000
)

// imporCols: kolom template impor/ekspor (urutan tampil). nik, nama, jenis_kelamin, tanggal_lahir wajib.
var imporCols = []string{
	"nik", "nama", "jenis_kelamin", "tempat_lahir", "tanggal_lahir", "agama", "pendidikan", "pekerjaan", "status_kawin",
	"golongan_darah", "warga_negara", "status_tinggal", "nama_ayah", "nama_ibu", "telepon", "alamat",
	"dusun", "rw", "rt", "no_kk", "hubungan_keluarga",
}

var imporWajib = []string{"nik", "nama", "jenis_kelamin", "tanggal_lahir"}

// imporAlias memetakan judul kolom yang umum dipakai (setelah normalisasi) ke nama kolom baku.
var imporAlias = map[string]string{
	"jk": "jenis_kelamin", "kelamin": "jenis_kelamin", "sex": "jenis_kelamin",
	"tgl_lahir": "tanggal_lahir", "tanggal_lahir": "tanggal_lahir", "tgl_lhr": "tanggal_lahir",
	"nomor_kk": "no_kk", "no_kk": "no_kk", "kk": "no_kk", "no_kartu_keluarga": "no_kk",
	"shdk": "hubungan_keluarga", "hubungan": "hubungan_keluarga", "status_hubungan_dalam_keluarga": "hubungan_keluarga",
	"nama_lengkap": "nama", "no_telepon": "telepon", "no_hp": "telepon", "hp": "telepon",
	"nama_dusun": "dusun", "dusun_rw_rt": "", "kewarganegaraan": "warga_negara",
}

// normHeader: huruf kecil, selain huruf/angka -> "_".
func normHeader(s string) string {
	s = strings.ToLower(strings.TrimSpace(strings.TrimPrefix(s, string(rune(0xFEFF)))))
	var b strings.Builder
	us := false
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			us = false
		} else if !us && b.Len() > 0 {
			b.WriteByte('_')
			us = true
		}
	}
	return strings.Trim(b.String(), "_")
}

func kolomBaku(h string) string {
	n := normHeader(h)
	if a, ok := imporAlias[n]; ok {
		return a
	}
	for _, c := range imporCols {
		if c == n {
			return c
		}
	}
	return ""
}

type baris struct {
	No  int // nomor baris pada berkas (judul = 1)
	Val map[string]string
}

type tabel struct {
	Dikenal   []string // kolom baku yang ditemukan
	Diabaikan []string // judul kolom yang tidak dikenali
	Rows      []baris
}

var (
	errTipeFile     = errors.New("file_type")
	errFileKosong   = errors.New("file_empty")
	errTerlaluBesar = errors.New("file_too_big")
	errBanyakBaris  = errors.New("too_many_rows")
)

type errKolomWajib struct{ Kolom []string }

func (e errKolomWajib) Error() string { return "missing columns: " + strings.Join(e.Kolom, ",") }

// bacaTabel membaca CSV (pemisah , ; atau tab, UTF-8/Latin-1) atau XLSX (lembar pertama) menjadi baris per kolom baku.
func bacaTabel(nama string, data []byte) (*tabel, error) {
	if len(data) == 0 {
		return nil, errFileKosong
	}
	var grid [][]string
	var err error
	switch {
	case bytes.HasPrefix(data, []byte("PK")) || strings.HasSuffix(strings.ToLower(nama), ".xlsx"):
		grid, err = bacaXLSX(data)
	case strings.HasSuffix(strings.ToLower(nama), ".csv") || strings.HasSuffix(strings.ToLower(nama), ".txt"):
		grid, err = bacaCSV(data)
	default:
		return nil, errTipeFile
	}
	if err != nil {
		return nil, err
	}
	return susunTabel(grid)
}

func bacaXLSX(data []byte) ([][]string, error) {
	f, err := excelize.OpenReader(bytes.NewReader(data))
	if err != nil {
		return nil, errTipeFile
	}
	defer f.Close()
	sheets := f.GetSheetList()
	if len(sheets) == 0 {
		return nil, errFileKosong
	}
	// RawCellValue: angka/tanggal apa adanya (NIK 16 digit tidak berubah jadi 3,2E+15; tanggal = nomor seri)
	return f.GetRows(sheets[0], excelize.Options{RawCellValue: true})
}

func bacaCSV(data []byte) ([][]string, error) {
	data = bytes.TrimPrefix(data, []byte{0xEF, 0xBB, 0xBF})
	if !utf8.Valid(data) { // Excel lama menyimpan Windows-1252: Latin-1 sudah cukup untuk huruf Indonesia
		rs := make([]rune, len(data))
		for i, b := range data {
			rs[i] = rune(b)
		}
		data = []byte(string(rs))
	}
	first := data
	if i := bytes.IndexByte(data, '\n'); i >= 0 {
		first = data[:i]
	}
	delim := ','
	if n := bytes.Count(first, []byte(";")); n > bytes.Count(first, []byte(",")) {
		delim = ';'
	}
	if n := bytes.Count(first, []byte("\t")); n > bytes.Count(first, []byte(string(delim))) {
		delim = '\t'
	}
	r := csv.NewReader(bytes.NewReader(data))
	r.Comma = delim
	r.FieldsPerRecord = -1
	r.LazyQuotes = true
	return r.ReadAll()
}

func bersihSel(s string) string {
	s = strings.TrimSpace(s)
	// "'3201..." = trik teks Excel; "'=..." = penawar injeksi rumus saat ekspor
	if len(s) > 1 && s[0] == '\'' {
		s = s[1:]
	}
	return s
}

func susunTabel(grid [][]string) (*tabel, error) {
	// judul = baris pertama yang tidak kosong
	h := 0
	for h < len(grid) && kosong(grid[h]) {
		h++
	}
	if h >= len(grid) {
		return nil, errFileKosong
	}
	idx := map[string]int{} // kolom baku -> indeks
	t := &tabel{}
	for i, raw := range grid[h] {
		k := kolomBaku(raw)
		if k == "" {
			if strings.TrimSpace(raw) != "" {
				t.Diabaikan = append(t.Diabaikan, strings.TrimSpace(raw))
			}
			continue
		}
		if _, dup := idx[k]; !dup {
			idx[k] = i
			t.Dikenal = append(t.Dikenal, k)
		}
	}
	var hilang []string
	for _, w := range imporWajib {
		if _, ok := idx[w]; !ok {
			hilang = append(hilang, w)
		}
	}
	if len(hilang) > 0 {
		return nil, errKolomWajib{hilang}
	}
	for i := h + 1; i < len(grid); i++ {
		if kosong(grid[i]) {
			continue
		}
		b := baris{No: i + 1, Val: map[string]string{}}
		for k, ci := range idx {
			if ci < len(grid[i]) {
				b.Val[k] = bersihSel(grid[i][ci])
			}
		}
		t.Rows = append(t.Rows, b)
		if len(t.Rows) > imporMaxRows {
			return nil, errBanyakBaris
		}
	}
	if len(t.Rows) == 0 {
		return nil, errFileKosong
	}
	return t, nil
}

func kosong(r []string) bool {
	for _, c := range r {
		if strings.TrimSpace(c) != "" {
			return false
		}
	}
	return true
}

// ---------------------------------------------------------------- normalisasi nilai

var reAngkaIlmiah = regexp.MustCompile(`^[0-9](\.[0-9]+)?[eE]\+?[0-9]+$`)

// normTgl menerima YYYY-MM-DD, DD-MM-YYYY, DD/MM/YYYY, D/M/YYYY, YYYY/MM/DD, dan nomor seri tanggal Excel.
func normTgl(s string) (string, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", true
	}
	for _, l := range []string{"2006-01-02", "02-01-2006", "2-1-2006", "02/01/2006", "2/1/2006", "2006/01/02"} {
		if t, err := time.Parse(l, s); err == nil {
			return t.Format("2006-01-02"), true
		}
	}
	if f, err := strconv.ParseFloat(s, 64); err == nil && f >= 1 && f < 80000 { // nomor seri Excel (basis 1899-12-30)
		return time.Date(1899, 12, 30, 0, 0, 0, 0, time.UTC).AddDate(0, 0, int(f)).Format("2006-01-02"), true
	}
	return s, false
}

func normJK(s string) string {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "l", "lk", "laki-laki", "laki laki", "pria":
		return "L"
	case "p", "pr", "perempuan", "wanita":
		return "P"
	}
	return strings.TrimSpace(s)
}

var shdkLabel = map[string]int{
	"kepala keluarga": 1, "kepala": 1, "suami": 2, "istri": 3, "anak": 4, "menantu": 5, "cucu": 6,
	"orangtua": 7, "orang tua": 7, "mertua": 8, "famili lain": 9, "famili": 9, "pembantu": 10, "lainnya": 11,
}

func normSHDK(s string) (int, bool) {
	s = strings.ToLower(strings.Join(strings.Fields(s), " "))
	if n, ok := shdkLabel[s]; ok {
		return n, true
	}
	n, err := strconv.Atoi(strings.TrimSuffix(s, ".0"))
	return n, err == nil && n >= 1 && n <= 11
}

// normAngka membuang ".0" di belakang bilangan bulat (Excel) agar lolos validasi kode referensi.
func normAngka(s string) string {
	s = strings.TrimSpace(s)
	if strings.HasSuffix(s, ".0") {
		if _, err := strconv.Atoi(strings.TrimSuffix(s, ".0")); err == nil {
			return strings.TrimSuffix(s, ".0")
		}
	}
	return s
}

func normNama(s string) string { return strings.ToLower(strings.Join(strings.Fields(s), " ")) }

func potong(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n]) + "…"
	}
	return s
}
