package integration

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"
)

func bacaCSVResp(t *testing.T, b []byte, delim rune) [][]string {
	t.Helper()
	b = bytes.TrimPrefix(b, []byte{0xEF, 0xBB, 0xBF})
	r := csv.NewReader(bytes.NewReader(b))
	r.Comma = delim
	rows, err := r.ReadAll()
	if err != nil {
		t.Fatalf("CSV tidak valid: %v", err)
	}
	return rows
}

func TestTemplateImporKolomSesuaiKontrak(t *testing.T) {
	e := newEnv(t)
	// csv
	r := e.ok("GET", "/penduduk/impor/template?format=csv&pemisah=%3B", nil, 200)
	rows := bacaCSVResp(t, r.Body, ';')
	if strings.Join(rows[0], ",") != strings.Join(imporHdr, ",") {
		t.Errorf("judul template csv = %v", rows[0])
	}
	if len(rows) != 3 {
		t.Errorf("template memuat %d baris (judul + 2 contoh)", len(rows))
	}
	// xlsx
	x := e.ok("GET", "/penduduk/impor/template", nil, 200)
	f, err := excelize.OpenReader(bytes.NewReader(x.Body))
	if err != nil {
		t.Fatalf("xlsx template tidak valid: %v", err)
	}
	defer f.Close()
	grid, _ := f.GetRows(f.GetSheetName(0))
	if strings.Join(grid[0], ",") != strings.Join(imporHdr, ",") {
		t.Errorf("judul template xlsx = %v", grid[0])
	}
	// contoh pada template harus lolos validasinya sendiri (tidak menyesatkan pengguna)
	var p pratinjau
	e.upload("/penduduk/impor/pratinjau", "template.xlsx", x.Body, map[string]string{"buat_wilayah": "1"}).JSON(&p)
	if p.MasalahTotal != 0 || p.AkanDiimpor != 2 || p.Keluarga != 1 {
		t.Errorf("contoh template ditolak oleh pemeriksanya sendiri: %+v", p)
	}
}

func TestEksporImporRoundTripAntarDesa(t *testing.T) {
	e1, e2 := newEnv(t), newEnv(t)
	var h hasilImpor
	e1.ok2("/penduduk/impor", "k.csv", csvStd(append(keluargaBaris("3201010000000040", wilayahKolom("Dusun A", "01", "02")), orangRow("Sendiri", "L", "1990-05-05", nil))...), map[string]string{"buat_wilayah": "1"}, 201).JSON(&h)

	for _, format := range []string{"csv", "xlsx"} {
		t.Run(format, func(t *testing.T) {
			r := e1.ok("GET", "/penduduk/ekspor?format="+format+"&pemisah=%3B", nil, 200)
			e3 := newEnv(t) // desa kosong baru untuk tiap format
			var p pratinjau
			e3.upload("/penduduk/impor/pratinjau", "ekspor."+format, r.Body, map[string]string{"buat_wilayah": "1"}).JSON(&p)
			if p.MasalahTotal != 0 || p.Total != 4 || p.Keluarga != 1 {
				t.Fatalf("hasil ekspor tidak bisa diimpor ulang: %+v", p)
			}
			e3.ok2("/penduduk/impor", "ekspor."+format, r.Body, map[string]string{"buat_wilayah": "1"}, 201)
			// isi identik: NIK, nama, KK, SHDK, wilayah (nama RT)
			q := `SELECT string_agg(p.nik||'|'||p.nama||'|'||coalesce(k.no_kk,'')||'|'||coalesce(p.hubungan_keluarga::text,'')||'|'||
				coalesce(rt.nama,''), ';' ORDER BY p.nik) FROM penduduk p LEFT JOIN keluarga k ON k.id=p.keluarga_id LEFT JOIN wilayah rt ON rt.id=p.wilayah_id`
			if a, b := scalar[string](e1, q), scalar[string](e3, q); a != b {
				t.Errorf("data berbeda setelah round-trip:\n asal : %s\n salin: %s", a, b)
			}
			// telepon (terenkripsi di DB) ikut ter-dekripsi lalu terenkripsi ulang dengan benar
			pid := scalar[int64](e3, "SELECT id FROM penduduk WHERE nama='Budi Santoso'")
			var d map[string]any
			e3.ok("GET", fmt.Sprintf("/penduduk/%d", pid), nil, 200).JSON(&d)
			if d["telepon"] != "081234567890" {
				t.Errorf("telepon setelah round-trip = %v", d["telepon"])
			}
		})
	}
	_ = e2
}

func TestEksporXLSXMenyimpanNIKSebagaiTeks(t *testing.T) {
	e := newEnv(t)
	e.orang("Budi", "L", "1980-01-01", map[string]any{"nik": "3201010101800001"})
	r := e.ok("GET", "/penduduk/ekspor", nil, 200)
	f, err := excelize.OpenReader(bytes.NewReader(r.Body))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	sh := f.GetSheetName(0)
	cell, _ := f.GetCellValue(sh, "A2")
	if cell != "3201010101800001" {
		t.Errorf("NIK di Excel = %q (harus 16 digit utuh)", cell)
	}
	typ, _ := f.GetCellType(sh, "A2")
	if typ != excelize.CellTypeSharedString && typ != excelize.CellTypeInlineString {
		t.Errorf("tipe sel NIK = %v, harapan teks (Excel akan mengubah angka 16 digit)", typ)
	}
}

func TestEksporMenetralkanInjeksiRumus(t *testing.T) {
	e := newEnv(t)
	e.orang("=HYPERLINK(\"http://jahat\")", "L", "1980-01-01", nil)
	e.orang("+cmd|' /C calc'!A0", "L", "1981-01-01", map[string]any{"alamat": "@SUM(1+1)"})
	r := e.ok("GET", "/penduduk/ekspor?format=csv", nil, 200)
	rows := bacaCSVResp(t, r.Body, ',')
	var ditemukan int
	for _, row := range rows[1:] {
		for _, c := range row {
			if strings.ContainsAny(c[:min(1, len(c))], "=+@") && c != "" {
				t.Errorf("sel diawali karakter rumus: %q", c)
			}
			if strings.HasPrefix(c, "'=") || strings.HasPrefix(c, "'+") || strings.HasPrefix(c, "'@") {
				ditemukan++
			}
		}
	}
	if ditemukan != 3 {
		t.Errorf("sel yang dinetralkan = %d, harapan 3 (2 nama + 1 alamat)", ditemukan)
	}
	// impor ulang membuang awalan ' sehingga data kembali persis
	e2 := newEnv(t)
	e2.ok2("/penduduk/impor", "e.csv", r.Body, nil, 201)
	if n := scalar[int](e2, "SELECT count(*) FROM penduduk WHERE nama LIKE '=HYPERLINK%'"); n != 1 {
		t.Errorf("nama asli tidak kembali setelah impor: %d", n)
	}
}

func TestEksporFilterStatusDanAudit(t *testing.T) {
	e := newEnv(t)
	hidup := e.orang("Hidup", "L", "1980-01-01", nil)
	mati := e.orang("Meninggal", "L", "1950-01-01", nil)
	_ = hidup
	e.ok("POST", "/mutasi/status", statusBody(mati, 2, hariIni()), 201)

	r := e.ok("GET", "/penduduk/ekspor?format=csv", nil, 200)
	rows := bacaCSVResp(t, r.Body, ',')
	if len(rows) != 2 {
		t.Errorf("default hanya penduduk hidup: %d baris data", len(rows)-1)
	}
	r = e.ok("GET", "/penduduk/ekspor?format=csv&status=semua", nil, 200)
	rows = bacaCSVResp(t, r.Body, ',')
	if len(rows) != 3 || rows[0][len(rows[0])-1] != "status_dasar" {
		t.Errorf("status=semua: %d baris, kolom terakhir %q", len(rows)-1, rows[0][len(rows[0])-1])
	}
	// setiap ekspor tercatat (siapa, berapa baris, format)
	var au auditList
	e.ok("GET", "/audit?aksi=ekspor", nil, 200).JSON(&au)
	if au.Total != 2 {
		t.Fatalf("audit ekspor = %d, harapan 2", au.Total)
	}
	if au.Data[0].User != "Penguji" || au.Data[0].Data["jumlah"].(float64) != 2 || au.Data[0].Data["status"] != "semua" {
		t.Errorf("rincian audit = %+v", au.Data[0])
	}
}

func TestEksporTerisolasiAntarDesa(t *testing.T) {
	e1, e2 := newEnv(t), newEnv(t)
	e1.orang("Rahasia Desa Satu", "L", "1980-01-01", nil)
	r := e2.ok("GET", "/penduduk/ekspor?format=csv", nil, 200)
	if strings.Contains(string(r.Body), "Rahasia") || len(bacaCSVResp(t, r.Body, ',')) != 1 {
		t.Errorf("ekspor desa 2 membocorkan data desa 1: %s", r.Body)
	}
}
