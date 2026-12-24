package integration

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"testing"
	"time"

	"github.com/xuri/excelize/v2"
)

// Kolom template impor — sengaja disalin di sini: berfungsi sebagai uji kontrak kolom.
var imporHdr = []string{
	"nik", "nama", "jenis_kelamin", "tempat_lahir", "tanggal_lahir", "agama", "pendidikan", "pekerjaan", "status_kawin",
	"golongan_darah", "warga_negara", "status_tinggal", "nama_ayah", "nama_ibu", "telepon", "alamat",
	"dusun", "rw", "rt", "no_kk", "hubungan_keluarga",
}

type rowMap map[string]string

func orangRow(nama, jk, tgl string, kv rowMap) rowMap {
	m := rowMap{"nama": nama, "jenis_kelamin": jk, "tanggal_lahir": tgl, "status_tinggal": "tetap"}
	t := mustTgl(tgl)
	m["nik"] = nikBaru(t, jk)
	for k, v := range kv {
		m[k] = v
	}
	return m
}

func csvBytes(header []string, rows []rowMap, delim rune) []byte {
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	w.Comma = delim
	w.Write(header)
	for _, r := range rows {
		rec := make([]string, len(header))
		for i, h := range header {
			rec[i] = r[h]
		}
		w.Write(rec)
	}
	w.Flush()
	return buf.Bytes()
}

func csvStd(rows ...rowMap) []byte { return csvBytes(imporHdr, rows, ',') }

type pratinjau struct {
	Total        int    `json:"total"`
	AkanDiimpor  int    `json:"akan_diimpor"`
	Dilewati     int    `json:"dilewati"`
	Keluarga     int    `json:"keluarga"`
	WilayahBaru  [3]int `json:"wilayah_baru"`
	MasalahTotal int    `json:"masalah_total"`
	Masalah      []struct {
		Baris int    `json:"baris"`
		Kolom string `json:"kolom"`
		Kode  string `json:"kode"`
	} `json:"masalah"`
	KolomDiabaikan []string `json:"kolom_diabaikan"`
	Code           string   `json:"code"`
}

func (p pratinjau) punya(baris int, kode string) bool {
	for _, e := range p.Masalah {
		if e.Baris == baris && e.Kode == kode {
			return true
		}
	}
	return false
}

type hasilImpor struct {
	ID       int64 `json:"id"`
	Penduduk int   `json:"penduduk"`
	Keluarga int   `json:"keluarga"`
	Wilayah  int   `json:"wilayah"`
	Dilewati int   `json:"dilewati"`
}

func wilayahKolom(dusun, rw, rt string) rowMap { return rowMap{"dusun": dusun, "rw": rw, "rt": rt} }

func gabung(a rowMap, b rowMap) rowMap {
	for k, v := range b {
		a[k] = v
	}
	return a
}

// keluargaBaris: kepala + istri + anak dengan wilayah yang sama.
func keluargaBaris(noKK string, w rowMap) []rowMap {
	return []rowMap{
		gabung(orangRow("Budi Santoso", "L", "1980-01-01", rowMap{"no_kk": noKK, "hubungan_keluarga": "1", "telepon": "081234567890", "alamat": "Jl. Mawar 1"}), w),
		gabung(orangRow("Siti Aminah", "P", "1982-02-02", rowMap{"no_kk": noKK, "hubungan_keluarga": "3"}), w),
		gabung(orangRow("Ani Budi", "P", "2010-03-03", rowMap{"no_kk": noKK, "hubungan_keluarga": "Anak"}), w),
	}
}

func TestImporPratinjauTidakMenyimpan(t *testing.T) {
	e := newEnv(t)
	rows := append(keluargaBaris("3201010000000001", wilayahKolom("Dusun A", "01", "01")),
		orangRow("Sendiri", "L", "1990-05-05", nil))
	var p pratinjau
	e.upload("/penduduk/impor/pratinjau", "data.csv", csvStd(rows...), map[string]string{"buat_wilayah": "1"}).JSON(&p)
	if p.Total != 4 || p.AkanDiimpor != 4 || p.Keluarga != 1 || p.MasalahTotal != 0 {
		t.Fatalf("pratinjau = %+v", p)
	}
	if p.WilayahBaru != [3]int{1, 1, 1} {
		t.Errorf("wilayah baru = %v", p.WilayahBaru)
	}
	if n := scalar[int](e, "SELECT count(*) FROM penduduk"); n != 0 {
		t.Errorf("pratinjau menyimpan %d penduduk", n)
	}
	if n := scalar[int](e, "SELECT count(*) FROM impor_batch"); n != 0 {
		t.Errorf("pratinjau membuat batch")
	}
	if n := scalar[int](e, "SELECT count(*) FROM wilayah WHERE nama='Dusun A'"); n != 0 {
		t.Errorf("pratinjau membuat wilayah")
	}
}

func TestImporMenyimpanPendudukKeluargaWilayahDanJejak(t *testing.T) {
	e := newEnv(t)
	rows := append(keluargaBaris("3201010000000001", wilayahKolom("Dusun A", "01", "02")), orangRow("Sendiri", "L", "1990-05-05", nil))
	var h hasilImpor
	e.ok2("/penduduk/impor", "warga.csv", csvStd(rows...), map[string]string{"buat_wilayah": "1"}, 201).JSON(&h)
	if h.Penduduk != 4 || h.Keluarga != 1 || h.Wilayah != 3 {
		t.Fatalf("hasil = %+v", h)
	}
	if n := scalar[int](e, "SELECT count(*) FROM penduduk WHERE impor_id=$1", h.ID); n != 4 {
		t.Errorf("penduduk ber-impor_id = %d", n)
	}
	// KK: kepala benar, anggota terhubung, wilayah mengikuti KK
	var kk int64
	var kepalaNama string
	if err := sharedQuery(e, "SELECT k.id, p.nama FROM keluarga k JOIN penduduk p ON p.id=k.kepala_penduduk_id WHERE k.no_kk='3201010000000001'").Scan(&kk, &kepalaNama); err != nil {
		t.Fatal(err)
	}
	if kepalaNama != "Budi Santoso" {
		t.Errorf("kepala = %s", kepalaNama)
	}
	if n := scalar[int](e, "SELECT count(*) FROM penduduk WHERE keluarga_id=$1", kk); n != 3 {
		t.Errorf("anggota = %d", n)
	}
	if shdk := scalar[int](e, "SELECT hubungan_keluarga FROM penduduk WHERE nama='Ani Budi'"); shdk != 4 {
		t.Errorf("SHDK 'Anak' = %d, harapan 4", shdk)
	}
	if n := scalar[int](e, "SELECT count(DISTINCT wilayah_id) FROM penduduk WHERE keluarga_id=$1", kk); n != 1 {
		t.Errorf("wilayah anggota beragam: %d", n)
	}
	if w := scalar[int](e, "SELECT wilayah_id FROM keluarga WHERE id=$1", kk); w != scalar[int](e, "SELECT wilayah_id FROM penduduk WHERE nama='Budi Santoso'") {
		t.Error("wilayah KK berbeda dengan wilayah kepala")
	}
	// log keluarga seperti input manual: 1 keluarga baru + 2 anggota masuk
	if got := kodeSeq(e.logKeluarga(kk)); len(got) != 3 || got[0] != 1 {
		t.Errorf("log keluarga = %v", got)
	}
	// wilayah dibuat bertingkat dan ditandai impor
	if n := scalar[int](e, "SELECT count(*) FROM wilayah WHERE impor_id=$1", h.ID); n != 3 {
		t.Errorf("wilayah impor = %d", n)
	}
	// telepon tersimpan terenkripsi, tetapi terbaca lewat API
	pid := scalar[int64](e, "SELECT id FROM penduduk WHERE nama='Budi Santoso'")
	if raw := scalar[string](e, "SELECT telepon FROM penduduk_detail WHERE penduduk_id=$1", pid); raw == "081234567890" || raw == "" {
		t.Errorf("telepon tidak terenkripsi: %q", raw)
	}
	var detail map[string]any
	e.ok("GET", fmt.Sprintf("/penduduk/%d", pid), nil, 200).JSON(&detail)
	if detail["telepon"] != "081234567890" {
		t.Errorf("telepon via API = %v", detail["telepon"])
	}
	// jejak: audit 'impor' + riwayat penduduk memuat asal impor + muncul di daftar impor
	au := e.auditRows("impor", h.ID)
	if len(au) != 1 || au[0].Aksi != "impor" || au[0].Data["nama_file"] != "warga.csv" {
		t.Errorf("audit impor = %+v", au)
	}
	var rw riwayat
	e.ok("GET", fmt.Sprintf("/penduduk/%d/riwayat", pid), nil, 200).JSON(&rw)
	var adaImpor bool
	for _, it := range rw.Data {
		adaImpor = adaImpor || it.Aksi == "impor"
	}
	if !adaImpor {
		t.Errorf("riwayat tidak memuat asal impor: %+v", rw.Data)
	}
	var daftar struct {
		Data []struct {
			ID       int64  `json:"id"`
			NamaFile string `json:"nama_file"`
			Penduduk int    `json:"penduduk"`
			Status   string `json:"status"`
			Oleh     string `json:"oleh"`
		} `json:"data"`
	}
	e.ok("GET", "/penduduk/impor", nil, 200).JSON(&daftar)
	if len(daftar.Data) != 1 || daftar.Data[0].Status != "selesai" || daftar.Data[0].Penduduk != 4 || daftar.Data[0].Oleh != "Penguji" {
		t.Errorf("daftar impor = %+v", daftar.Data)
	}
	// data hasil impor ikut dinilai pemeriksa kualitas tanpa galat, dan tidak memicu aturan struktural
	e.harapTemuan("kk_tanpa_kepala")
	e.harapTemuan("kk_beda_wilayah")
}

func TestImporKetatMenolakSeluruhBerkas(t *testing.T) {
	e := newEnv(t)
	rows := []rowMap{
		orangRow("Valid", "L", "1990-01-01", nil),
		orangRow("Tanggal Rusak", "L", "1990-01-01", rowMap{"tanggal_lahir": "31-02-1990x"}),
		orangRow("Agama Salah", "L", "1990-01-01", rowMap{"agama": "99"}),
		orangRow("", "L", "1990-01-01", nil),
	}
	r := e.upload("/penduduk/impor", "x.csv", csvStd(rows...), nil)
	if r.Code != 422 {
		t.Fatalf("kode %d, harapan 422: %s", r.Code, r.Body)
	}
	var p pratinjau
	r.JSON(&p)
	if p.Code != "import_has_errors" || p.MasalahTotal != 3 {
		t.Fatalf("respons = %+v", p)
	}
	for _, c := range []struct {
		baris int
		kode  string
	}{{3, "tanggal_tak_valid"}, {4, "tidak_valid"}, {5, "wajib"}} {
		if !p.punya(c.baris, c.kode) {
			t.Errorf("baris %d kode %s tidak dilaporkan: %+v", c.baris, c.kode, p.Masalah)
		}
	}
	if scalar[int](e, "SELECT count(*) FROM penduduk") != 0 || scalar[int](e, "SELECT count(*) FROM impor_batch") != 0 {
		t.Error("mode ketat menyimpan sebagian data")
	}
}

func TestImporLewatiBarisBermasalahDanKKUtuh(t *testing.T) {
	e := newEnv(t)
	w := wilayahKolom("Dusun A", "01", "01")
	kk := keluargaBaris("3201010000000001", w)
	kk[2]["tanggal_lahir"] = "bukan-tanggal" // anak bermasalah => seluruh KK dilewati
	rows := append([]rowMap{orangRow("Lolos", "L", "1990-01-01", nil), orangRow("Gagal", "L", "1990-01-01", rowMap{"jenis_kelamin": "X"})}, kk...)

	var p pratinjau
	e.upload("/penduduk/impor/pratinjau", "x.csv", csvStd(rows...), map[string]string{"lewati_error": "1", "buat_wilayah": "1"}).JSON(&p)
	if p.AkanDiimpor != 1 || p.Dilewati != 4 || p.Keluarga != 0 {
		t.Fatalf("pratinjau = %+v", p)
	}
	if !p.punya(4, "kk_dilewati") || !p.punya(5, "kk_dilewati") {
		t.Errorf("anggota KK sehat harus ditandai kk_dilewati: %+v", p.Masalah)
	}

	var h hasilImpor
	e.ok2("/penduduk/impor", "x.csv", csvStd(rows...), map[string]string{"lewati_error": "1", "buat_wilayah": "1"}, 201).JSON(&h)
	if h.Penduduk != 1 || h.Keluarga != 0 || h.Dilewati != 4 {
		t.Fatalf("hasil = %+v", h)
	}
	if n := scalar[int](e, "SELECT count(*) FROM keluarga"); n != 0 {
		t.Errorf("KK parsial tersimpan: %d", n)
	}
	if n := scalar[string](e, "SELECT string_agg(nama, ',') FROM penduduk"); n != "Lolos" {
		t.Errorf("penduduk tersimpan = %s", n)
	}
	// baris yang dilewati tidak boleh ikut membuat wilayah: hanya wilayah bawaan env (dusun, RW, RT)
	if n := scalar[int](e, "SELECT count(*) FROM wilayah"); n != 3 {
		t.Errorf("jumlah wilayah = %d (wilayah dari baris yang dilewati ikut dibuat?)", n)
	}
}

func TestImporValidasiLintasBaris(t *testing.T) {
	e := newEnv(t)
	ada := e.orang("Sudah Ada", "L", "1970-01-01", nil)
	nikAda := scalar[string](e, "SELECT nik FROM penduduk WHERE id=$1", ada)
	kkAda := e.kk(ada)
	noKKAda := scalar[string](e, "SELECT no_kk FROM keluarga WHERE id=$1", kkAda)
	w := wilayahKolom("Dusun A", "01", "01")

	dobel := orangRow("Dobel Pertama", "L", "1990-01-01", nil)
	rows := []rowMap{
		orangRow("NIK Terdaftar", "L", "1990-01-01", rowMap{"nik": nikAda}), // baris 2
		dobel, // baris 3
		gabung(orangRow("Dobel Kedua", "L", "1990-01-01", rowMap{"nik": dobel["nik"]}), nil),                                                                 // baris 4
		gabung(orangRow("KK Ada", "L", "1990-01-01", rowMap{"no_kk": noKKAda, "hubungan_keluarga": "1"}), w),                                                 // baris 5
		gabung(orangRow("Anggota Tanpa Kepala", "P", "1990-01-01", rowMap{"no_kk": "3201010000000002", "hubungan_keluarga": "3"}), w),                        // baris 6
		gabung(orangRow("Kepala A", "L", "1980-01-01", rowMap{"no_kk": "3201010000000003", "hubungan_keluarga": "1"}), w),                                    // 7
		gabung(orangRow("Kepala B", "L", "1981-01-01", rowMap{"no_kk": "3201010000000003", "hubungan_keluarga": "1"}), w),                                    // 8
		gabung(orangRow("Beda RT 1", "L", "1980-01-01", rowMap{"no_kk": "3201010000000004", "hubungan_keluarga": "1"}), w),                                   // 9
		gabung(orangRow("Beda RT 2", "P", "1981-01-01", rowMap{"no_kk": "3201010000000004", "hubungan_keluarga": "3"}), wilayahKolom("Dusun A", "01", "02")), // 10
		orangRow("KK Tanpa RT", "L", "1980-01-01", rowMap{"no_kk": "3201010000000005", "hubungan_keluarga": "1"}),                                            // 11
		gabung(orangRow("Wilayah Tak Ada", "L", "1980-01-01", nil), wilayahKolom("Dusun Hantu", "09", "09")),                                                 // 12
		orangRow("SHDK Salah", "L", "1980-01-01", rowMap{"no_kk": "3201010000000006", "hubungan_keluarga": "99"}),                                            // 13
		orangRow("SHDK Tanpa KK", "L", "1980-01-01", rowMap{"hubungan_keluarga": "1"}),                                                                       // 14
		orangRow("NIK Ilmiah", "L", "1980-01-01", rowMap{"nik": "3,20101E+15"}),                                                                              // 15 (bukan angka ilmiah baku => tidak valid)
		orangRow("NIK Ilmiah 2", "L", "1980-01-01", rowMap{"nik": "3.201010101800001E+15"}),                                                                  // 16
		orangRow("Wilayah Separuh", "L", "1980-01-01", rowMap{"dusun": "Dusun A"}),                                                                           // 17
	}
	// RT bawaan env ("Dusun 0101"/01/01) tidak sama dengan "Dusun A": buat sebuah RT yang dipakai baris 5-7 agar wilayahnya valid
	e.exec("INSERT INTO wilayah(level, nama) VALUES(1, 'Dusun A')")
	dA := scalar[int](e, "SELECT id FROM wilayah WHERE nama='Dusun A'")
	e.exec("INSERT INTO wilayah(parent_id, level, nama) VALUES($1, 2, '01')", dA)
	rwA := scalar[int](e, "SELECT id FROM wilayah WHERE parent_id=$1", dA)
	e.exec("INSERT INTO wilayah(parent_id, level, nama) VALUES($1, 3, '01'), ($1, 3, '02')", rwA)

	var p pratinjau
	e.upload("/penduduk/impor/pratinjau", "x.csv", csvStd(rows...), nil).JSON(&p)
	want := []struct {
		baris int
		kode  string
	}{
		{2, "nik_terdaftar"}, {4, "nik_dobel_file"}, {5, "kk_terdaftar"}, {6, "kk_tanpa_kepala"}, {8, "kk_kepala_ganda"},
		{10, "kk_beda_wilayah"}, {11, "kk_butuh_rt"}, {12, "wilayah_tak_ada"}, {13, "tidak_valid"}, {14, "no_kk"},
		{16, "format_angka"}, {17, "wilayah_tak_lengkap"},
	}
	for _, c := range want {
		if c.kode == "no_kk" { // kolom no_kk wajib bila ada hubungan_keluarga
			var ok bool
			for _, er := range p.Masalah {
				ok = ok || (er.Baris == c.baris && er.Kolom == "no_kk" && er.Kode == "wajib")
			}
			if !ok {
				t.Errorf("baris %d: no_kk wajib tidak dilaporkan: %+v", c.baris, p.Masalah)
			}
			continue
		}
		if !p.punya(c.baris, c.kode) {
			t.Errorf("baris %d: kode %s tidak dilaporkan: %+v", c.baris, c.kode, p.Masalah)
		}
	}
	// baris yang sehat tidak diberi error
	for _, er := range p.Masalah {
		if er.Baris == 3 {
			t.Errorf("baris 3 sehat tetapi dilaporkan: %+v", er)
		}
	}
}

func TestImporFormatFleksibel(t *testing.T) {
	e := newEnv(t)
	// pemisah ';', BOM, judul kolom alias, tanggal DD/MM/YYYY, JK tertulis, SHDK berupa teks
	hdr := []string{"NIK", "Nama Lengkap", "JK", "Tgl Lahir", "No KK", "SHDK", "Dusun", "RW", "RT", "Kolom Tak Dikenal"}
	rows := []rowMap{
		{"NIK": nikBaru(mustTgl("1980-01-05"), "L"), "Nama Lengkap": "Budi", "JK": "Laki-laki", "Tgl Lahir": "05/01/1980", "No KK": "3201010000000010", "SHDK": "Kepala Keluarga", "Dusun": "D1", "RW": "1", "RT": "1", "Kolom Tak Dikenal": "x"},
		{"NIK": nikBaru(mustTgl("1982-03-04"), "P"), "Nama Lengkap": "Siti", "JK": "Perempuan", "Tgl Lahir": "04-03-1982", "No KK": "3201010000000010", "SHDK": "istri", "Dusun": "D1", "RW": "1", "RT": "1"},
	}
	data := append([]byte{0xEF, 0xBB, 0xBF}, csvBytes(hdr, rows, ';')...)
	var p pratinjau
	e.upload("/penduduk/impor/pratinjau", "data.csv", data, map[string]string{"buat_wilayah": "1"}).JSON(&p)
	if p.MasalahTotal != 0 || p.AkanDiimpor != 2 {
		t.Fatalf("pratinjau = %+v", p)
	}
	if len(p.KolomDiabaikan) != 1 || p.KolomDiabaikan[0] != "Kolom Tak Dikenal" {
		t.Errorf("kolom diabaikan = %v", p.KolomDiabaikan)
	}
	e.ok2("/penduduk/impor", "data.csv", data, map[string]string{"buat_wilayah": "1"}, 201)
	if tgl := scalar[string](e, "SELECT tanggal_lahir::text FROM penduduk WHERE nama='Budi'"); tgl != "1980-01-05" {
		t.Errorf("tanggal = %s", tgl)
	}
	if jk := scalar[string](e, "SELECT jenis_kelamin::text FROM penduduk WHERE nama='Siti'"); jk != "P" {
		t.Errorf("jk = %s", jk)
	}
}

func TestImporExcelXLSX(t *testing.T) {
	e := newEnv(t)
	f := excelize.NewFile()
	sh := f.GetSheetName(0)
	for i, h := range imporHdr {
		c, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetCellStr(sh, c, h)
	}
	put := func(row int, m rowMap) {
		for i, h := range imporHdr {
			c, _ := excelize.CoordinatesToCellName(i+1, row)
			f.SetCellStr(sh, c, m[h])
		}
	}
	put(2, orangRow("Dari Excel", "L", "1985-06-07", rowMap{"agama": "1"}))
	// tanggal sebagai nomor seri Excel (1985-06-07 = 31205) dan NIK sebagai angka
	r3 := orangRow("Serial Tanggal", "P", "1985-06-07", nil)
	put(3, r3)
	c, _ := excelize.CoordinatesToCellName(5, 3)
	f.SetCellInt(sh, c, 31205)
	var buf bytes.Buffer
	if err := f.Write(&buf); err != nil {
		t.Fatal(err)
	}
	e.ok2("/penduduk/impor", "data.xlsx", buf.Bytes(), nil, 201)
	if tgl := scalar[string](e, "SELECT tanggal_lahir::text FROM penduduk WHERE nama='Serial Tanggal'"); tgl != "1985-06-07" {
		t.Errorf("nomor seri tanggal -> %s", tgl)
	}
	if a := scalar[int](e, "SELECT agama FROM penduduk WHERE nama='Dari Excel'"); a != 1 {
		t.Errorf("agama = %d", a)
	}
}

func TestImporBerkasTidakValid(t *testing.T) {
	e := newEnv(t)
	cases := []struct {
		nama string
		data []byte
		kode string
	}{
		{"x.pdf", []byte("%PDF-1.4"), "import_file_type"},
		{"kosong.csv", []byte(""), "import_file_empty"},
		{"judul-saja.csv", []byte("nik,nama,jenis_kelamin,tanggal_lahir\n"), "import_file_empty"},
		{"tanpa-nik.csv", []byte("nama,jenis_kelamin,tanggal_lahir\nA,L,1990-01-01\n"), "import_missing_columns"},
	}
	for _, c := range cases {
		r := e.upload("/penduduk/impor/pratinjau", c.nama, c.data, nil)
		var o struct {
			Code string `json:"code"`
		}
		r.JSON(&o)
		if r.Code != 422 || o.Code != c.kode {
			t.Errorf("%s: kode %d/%s, harapan 422/%s", c.nama, r.Code, o.Code, c.kode)
		}
	}
	// tanpa berkas sama sekali
	req := e.do("POST", "/penduduk/impor/pratinjau", map[string]string{})
	if req.Code != 400 && req.Code != 413 {
		t.Errorf("tanpa berkas: kode %d", req.Code)
	}
}

func (e *Env) ok2(path, nama string, data []byte, f map[string]string, want int) Resp {
	e.t.Helper()
	r := e.upload(path, nama, data, f)
	if r.Code != want {
		e.t.Fatalf("POST %s: kode %d, harapan %d\n%s", path, r.Code, want, r.Body)
	}
	return r
}

// ---------------------------------------------------------------- batal

func imporKeluarga(t *testing.T, e *Env, noKK string) hasilImpor {
	t.Helper()
	var h hasilImpor
	e.ok2("/penduduk/impor", "k.csv", csvStd(keluargaBaris(noKK, wilayahKolom("Dusun B", "02", "03"))...), map[string]string{"buat_wilayah": "1"}, 201).JSON(&h)
	return h
}

func TestImporBatalMenghapusSemuaDanBisaDiimporUlang(t *testing.T) {
	e := newEnv(t)
	pra := scalar[int](e, "SELECT count(*) FROM wilayah") // wilayah bawaan env harus tetap ada
	h := imporKeluarga(t, e, "3201010000000020")
	if scalar[int](e, "SELECT count(*) FROM penduduk") != 3 {
		t.Fatal("setup impor gagal")
	}

	e.ok("DELETE", fmt.Sprintf("/penduduk/impor/%d", h.ID), nil, 204)

	for tbl, want := range map[string]int{"penduduk": 0, "penduduk_detail": 0, "keluarga": 0, "log_keluarga": 0} {
		if n := scalar[int](e, "SELECT count(*) FROM "+tbl); n != want {
			t.Errorf("%s tersisa %d", tbl, n)
		}
	}
	if n := scalar[int](e, "SELECT count(*) FROM wilayah"); n != pra {
		t.Errorf("wilayah = %d, harapan %d (wilayah impor dihapus, bawaan tetap)", n, pra)
	}
	if st := scalar[string](e, "SELECT status FROM impor_batch WHERE id=$1", h.ID); st != "dibatalkan" {
		t.Errorf("status batch = %s", st)
	}
	au := e.auditRows("impor", h.ID)
	if len(au) != 2 || au[1].Aksi != "impor_batal" {
		t.Fatalf("audit = %+v", au)
	}
	if niks, _ := au[1].Data["nik"].([]any); len(niks) != 3 {
		t.Errorf("audit memuat %d NIK, harapan 3", len(niks))
	}
	// dua kali dibatalkan -> 409; impor tidak ada -> 404
	e.ok("DELETE", fmt.Sprintf("/penduduk/impor/%d", h.ID), nil, 409)
	e.ok("DELETE", "/penduduk/impor/999999", nil, 404)
	// data yang sama bisa diimpor lagi
	imporKeluarga(t, e, "3201010000000020")
	if scalar[int](e, "SELECT count(*) FROM penduduk") != 3 {
		t.Error("impor ulang gagal")
	}
}

func TestImporBatalDitolakBilaDataSudahDiubahAtauDipakai(t *testing.T) {
	type kasus struct {
		nama, kode string
		ubah       func(e *Env, h hasilImpor)
	}
	pid := func(e *Env, nama string) int64 {
		return scalar[int64](e, "SELECT id FROM penduduk WHERE nama=$1", nama)
	}
	kasusAll := []kasus{
		{"diedit", "import_blocked_edited", func(e *Env, h hasilImpor) {
			id := pid(e, "Siti Aminah")
			e.ok("PUT", fmt.Sprintf("/penduduk/%d", id), map[string]any{
				"nik": scalar[string](e, "SELECT nik FROM penduduk WHERE id=$1", id), "nama": "Siti A.", "jenis_kelamin": "P",
				"tanggal_lahir": "1982-02-02", "status_tinggal": "tetap"}, 204)
		}},
		{"ada peristiwa", "import_blocked_events", func(e *Env, h hasilImpor) {
			e.ok("POST", "/mutasi/status", statusBody(pid(e, "Ani Budi"), 3, hariIni()), 201)
		}},
		{"anggota lain ditambah", "import_blocked_family", func(e *Env, h hasilImpor) {
			kk := scalar[int64](e, "SELECT id FROM keluarga WHERE impor_id=$1", h.ID)
			lain := e.orang("Orang Luar", "L", "1999-01-01", nil)
			e.anggota(kk, lain, 9)
		}},
		{"foto diunggah", "import_blocked_used", func(e *Env, h hasilImpor) {
			e.exec("INSERT INTO penduduk_foto(penduduk_id, tipe, data) VALUES($1,'image/png','\\x89504e47')", pid(e, "Budi Santoso"))
		}},
		{"RT impor dipakai data manual", "import_blocked_used", func(e *Env, h hasilImpor) {
			rt := scalar[int](e, "SELECT id FROM wilayah WHERE impor_id=$1 AND level=3", h.ID)
			e.orang("Warga Manual", "L", "1999-01-01", map[string]any{"wilayah_id": rt})
		}},
	}
	for i, k := range kasusAll {
		t.Run(k.nama, func(t *testing.T) {
			e := newEnv(t)
			h := imporKeluarga(t, e, fmt.Sprintf("32010100000001%02d", i))
			k.ubah(e, h)
			before := scalar[int](e, "SELECT count(*) FROM penduduk")
			r := e.do("DELETE", fmt.Sprintf("/penduduk/impor/%d", h.ID), nil)
			var o struct {
				Code string `json:"code"`
			}
			r.JSON(&o)
			if r.Code != 409 || o.Code != k.kode {
				t.Fatalf("kode %d/%s, harapan 409/%s", r.Code, o.Code, k.kode)
			}
			// ditolak = tidak ada yang berubah (transaksi dibatalkan utuh)
			if n := scalar[int](e, "SELECT count(*) FROM penduduk"); n != before {
				t.Errorf("penduduk %d -> %d setelah penolakan", before, n)
			}
			if st := scalar[string](e, "SELECT status FROM impor_batch WHERE id=$1", h.ID); st != "selesai" {
				t.Errorf("status batch = %s", st)
			}
			if n := scalar[int](e, "SELECT count(*) FROM keluarga WHERE impor_id=$1", h.ID); n != 1 {
				t.Errorf("KK impor = %d, harapan tetap 1", n)
			}
			if n := scalar[int](e, "SELECT count(*) FROM audit_log WHERE aksi='impor_batal'"); n != 0 {
				t.Errorf("penolakan meninggalkan audit impor_batal")
			}
		})
	}
}

func TestImporTerisolasiAntarDesa(t *testing.T) {
	e1, e2 := newEnv(t), newEnv(t)
	h := imporKeluarga(t, e1, "3201010000000030")
	var d struct {
		Data []any `json:"data"`
	}
	e2.ok("GET", "/penduduk/impor", nil, 200).JSON(&d)
	if len(d.Data) != 0 {
		t.Errorf("desa 2 melihat %d impor desa 1", len(d.Data))
	}
	e2.ok("DELETE", fmt.Sprintf("/penduduk/impor/%d", h.ID), nil, 404)
	if scalar[int](e1, "SELECT count(*) FROM penduduk") != 3 {
		t.Error("desa 1 kehilangan data")
	}
	// NIK yang sama boleh diimpor di desa lain
	e2.ok2("/penduduk/impor", "k.csv", csvStd(keluargaBaris("3201010000000030", wilayahKolom("X", "1", "1"))...), map[string]string{"buat_wilayah": "1"}, 201)
}

func TestImporHakAkses(t *testing.T) {
	lihat := newEnvLevel(t, 1)
	lihat.ok("GET", "/penduduk/impor", nil, 200)
	lihat.ok("GET", "/penduduk/impor/template", nil, 200)
	if r := lihat.upload("/penduduk/impor/pratinjau", "x.csv", csvStd(orangRow("A", "L", "1990-01-01", nil)), nil); r.Code != 403 {
		t.Errorf("pratinjau level 1: %d", r.Code)
	}
	if r := lihat.upload("/penduduk/impor", "x.csv", csvStd(orangRow("A", "L", "1990-01-01", nil)), nil); r.Code != 403 {
		t.Errorf("impor level 1: %d", r.Code)
	}
	lihat.ok("GET", "/penduduk/ekspor", nil, 403)

	ubah := newEnvLevel(t, 2)
	ubah.ok2("/penduduk/impor", "x.csv", csvStd(orangRow("A", "L", "1990-01-01", nil)), nil, 201)
	id := scalar[int64](ubah, "SELECT id FROM impor_batch")
	ubah.ok("DELETE", fmt.Sprintf("/penduduk/impor/%d", id), nil, 403) // batal butuh level 3
	ubah.ok("GET", "/penduduk/ekspor", nil, 200)
}

func mustTgl(s string) time.Time {
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		panic(err)
	}
	return t
}
