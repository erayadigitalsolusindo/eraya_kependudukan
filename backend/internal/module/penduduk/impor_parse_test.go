package penduduk

import (
	"errors"
	"strings"
	"testing"
)

func TestNormTgl(t *testing.T) {
	ok := map[string]string{
		"1980-01-05": "1980-01-05", "05-01-1980": "1980-01-05", "5-1-1980": "1980-01-05", "05/01/1980": "1980-01-05",
		"5/1/1980": "1980-01-05", "1980/01/05": "1980-01-05", "31205": "1985-06-07", " 1980-01-05 ": "1980-01-05", "": "",
	}
	for in, want := range ok {
		if got, valid := normTgl(in); !valid || got != want {
			t.Errorf("normTgl(%q) = %q,%v; harapan %q", in, got, valid, want)
		}
	}
	for _, bad := range []string{"31-02-1980", "besok", "1980-13-01", "12/31/1980", "0", "-5", "99999999"} {
		if _, valid := normTgl(bad); valid {
			t.Errorf("normTgl(%q) seharusnya tidak valid", bad)
		}
	}
}

func TestNormSHDKDanJK(t *testing.T) {
	for in, want := range map[string]int{"1": 1, "Kepala Keluarga": 1, "  kepala  ": 1, "ISTRI": 3, "Anak": 4, "orang tua": 7, "Orangtua": 7, "11": 11, "4.0": 4} {
		if got, ok := normSHDK(in); !ok || got != want {
			t.Errorf("normSHDK(%q) = %d,%v; harapan %d", in, got, ok, want)
		}
	}
	for _, bad := range []string{"", "0", "12", "ayah", "kepala keluarga x"} {
		if _, ok := normSHDK(bad); ok {
			t.Errorf("normSHDK(%q) seharusnya ditolak", bad)
		}
	}
	for in, want := range map[string]string{"l": "L", "Laki-laki": "L", "PRIA": "L", "p": "P", "Perempuan": "P", "wanita": "P", "X": "X"} {
		if got := normJK(in); got != want {
			t.Errorf("normJK(%q) = %q; harapan %q", in, got, want)
		}
	}
}

func TestNormHeaderDanAlias(t *testing.T) {
	for in, want := range map[string]string{
		"NIK": "nik", " Nama Lengkap ": "nama", "JK": "jenis_kelamin", "Tgl. Lahir": "tanggal_lahir", "No. KK": "no_kk", "SHDK": "hubungan_keluarga",
		"Jenis Kelamin": "jenis_kelamin", "Status Kawin": "status_kawin", "RT": "rt", "No HP": "telepon", "Tidak Dikenal": "", "": "",
	} {
		if got := kolomBaku(in); got != want {
			t.Errorf("kolomBaku(%q) = %q; harapan %q", in, got, want)
		}
	}
	if got := normHeader(string(rune(0xFEFF)) + "NIK"); got != "nik" {
		t.Errorf("BOM tidak dibuang: %q", got)
	}
}

func TestBacaCSVDeteksiPemisahDanSandi(t *testing.T) {
	for _, sep := range []string{",", ";", "\t"} {
		data := "NIK" + sep + "Nama" + sep + "JK" + sep + "Tgl Lahir" + "\n" +
			"'3201010101800001" + sep + "Budi" + sep + "L" + sep + "1980-01-01" + "\n" +
			sep + sep + sep + "\n" + // baris kosong dilewati
			"3201010101800002" + sep + "\"Siti, A.\"" + sep + "P" + sep + "1982-02-02" + "\n"
		tb, err := bacaTabel("x.csv", []byte(data))
		if err != nil {
			t.Fatalf("pemisah %q: %v", sep, err)
		}
		if len(tb.Rows) != 2 {
			t.Fatalf("pemisah %q: %d baris", sep, len(tb.Rows))
		}
		if tb.Rows[0].Val["nik"] != "3201010101800001" {
			t.Errorf("apostrof awal tidak dibuang: %q", tb.Rows[0].Val["nik"])
		}
		if tb.Rows[0].No != 2 || tb.Rows[1].No != 4 {
			t.Errorf("nomor baris = %d,%d (harus mengikuti berkas, baris kosong ikut dihitung)", tb.Rows[0].No, tb.Rows[1].No)
		}
		if sep != "," && tb.Rows[1].Val["nama"] != "Siti, A." {
			t.Errorf("nama berkoma = %q", tb.Rows[1].Val["nama"])
		}
	}
}

func TestBacaCSVBOMDanLatin1(t *testing.T) {
	head := "nik,nama,jenis_kelamin,tanggal_lahir\n"
	utf := "\xef\xbb\xbf" + head + "3201010101800001,Jos\xc3\xa9,L,1980-01-01\n"
	if tb, err := bacaTabel("a.csv", []byte(utf)); err != nil || tb.Rows[0].Val["nama"] != "José" {
		t.Errorf("UTF-8+BOM: %v %v", tb, err)
	}
	latin := head + "3201010101800001,Jos\xe9,L,1980-01-01\n" // Windows-1252/Latin-1
	if tb, err := bacaTabel("a.csv", []byte(latin)); err != nil || tb.Rows[0].Val["nama"] != "José" {
		t.Errorf("Latin-1: %v %v", tb, err)
	}
}

func TestBacaTabelKesalahan(t *testing.T) {
	if _, err := bacaTabel("a.csv", nil); !errors.Is(err, errFileKosong) {
		t.Errorf("kosong: %v", err)
	}
	if _, err := bacaTabel("a.pdf", []byte("%PDF")); !errors.Is(err, errTipeFile) {
		t.Errorf("tipe: %v", err)
	}
	if _, err := bacaTabel("a.xlsx", []byte("PKbukan-zip")); !errors.Is(err, errTipeFile) {
		t.Errorf("xlsx rusak: %v", err)
	}
	var km errKolomWajib
	_, err := bacaTabel("a.csv", []byte("nama,tanggal_lahir\nA,1990-01-01\n"))
	if !errors.As(err, &km) || strings.Join(km.Kolom, ",") != "nik,jenis_kelamin" {
		t.Errorf("kolom wajib: %v", err)
	}
	if _, err := bacaTabel("a.csv", []byte("nik,nama,jenis_kelamin,tanggal_lahir\n")); !errors.Is(err, errFileKosong) {
		t.Errorf("judul saja: %v", err)
	}
	var sb strings.Builder
	sb.WriteString("nik,nama,jenis_kelamin,tanggal_lahir\n")
	for i := 0; i <= imporMaxRows; i++ {
		sb.WriteString("3201010101800001,A,L,1980-01-01\n")
	}
	if _, err := bacaTabel("a.csv", []byte(sb.String())); !errors.Is(err, errBanyakBaris) {
		t.Errorf("terlalu banyak baris: %v", err)
	}
}

func TestPeriksaBarisMemakaiAturanInputManual(t *testing.T) {
	baik := baris{No: 2, Val: map[string]string{"nik": "3201010101800001", "nama": "Budi", "jenis_kelamin": "laki-laki", "tanggal_lahir": "01/01/1980", "agama": "1.0"}}
	if p := periksaBaris(baik); len(p.Errs) != 0 || p.B.coreCols == nil {
		t.Fatalf("baris sah ditolak: %+v", p.Errs)
	}
	kasus := map[string]struct{ kolom, kode string }{
		"nik pendek":           {"nik", "tidak_valid"},
		"nama kosong":          {"nama", "wajib"},
		"jk salah":             {"jenis_kelamin", "tidak_valid"},
		"agama salah":          {"agama", "tidak_valid"},
		"telepon salah":        {"telepon", "tidak_valid"},
		"status tinggal salah": {"status_tinggal", "tidak_valid"},
	}
	ubah := map[string][2]string{
		"nik pendek": {"nik", "123"}, "nama kosong": {"nama", ""}, "jk salah": {"jenis_kelamin", "Z"}, "agama salah": {"agama", "99"},
		"telepon salah": {"telepon", "abc"}, "status tinggal salah": {"status_tinggal", "kontrak"},
	}
	for nama, c := range kasus {
		v := map[string]string{}
		for k, x := range baik.Val {
			v[k] = x
		}
		v[ubah[nama][0]] = ubah[nama][1]
		p := periksaBaris(baris{No: 5, Val: v})
		if len(p.Errs) != 1 || p.Errs[0].Kolom != c.kolom || p.Errs[0].Kode != c.kode || p.Errs[0].Baris != 5 {
			t.Errorf("%s: %+v, harapan %s/%s", nama, p.Errs, c.kolom, c.kode)
		}
	}
	// notasi ilmiah Excel pada NIK dilaporkan khusus (bukan "tidak valid" biasa)
	v := map[string]string{"nik": "3.201010101800001E+15", "nama": "A", "jenis_kelamin": "L", "tanggal_lahir": "1980-01-01"}
	if p := periksaBaris(baris{No: 3, Val: v}); len(p.Errs) != 1 || p.Errs[0].Kode != "format_angka" {
		t.Errorf("notasi ilmiah: %+v", p.Errs)
	}
}
