package integration

import (
	"fmt"
	"sort"
	"testing"
	"time"
)

type temuan struct {
	Kode  string `json:"kode"`
	Total int    `json:"total"`
	Page  int    `json:"page"`
	Size  int    `json:"size"`
	Data  []struct {
		ID   int64  `json:"id"`
		Nama string `json:"nama"`
		NIK  string `json:"nik"`
		NoKK string `json:"no_kk"`
		Info string `json:"info"`
	} `json:"data"`
}

// ids mengembalikan id penduduk/KK yang terdeteksi aturan `kode` (halaman pertama).
func (e *Env) temuanIDs(kode string) []int64 {
	e.t.Helper()
	var r temuan
	e.ok("GET", "/kualitas/"+kode, nil, 200).JSON(&r)
	if r.Total != len(r.Data) && r.Total <= r.Size {
		e.t.Fatalf("%s: total %d tetapi %d baris", kode, r.Total, len(r.Data))
	}
	out := make([]int64, 0, len(r.Data))
	for _, d := range r.Data {
		out = append(out, d.ID)
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

// harapTemuan memastikan himpunan temuan aturan = want (tanpa memperhatikan urutan).
func (e *Env) harapTemuan(kode string, want ...int64) {
	e.t.Helper()
	got := e.temuanIDs(kode)
	w := append([]int64{}, want...)
	sort.Slice(w, func(i, j int) bool { return w[i] < w[j] })
	if fmt.Sprint(got) != fmt.Sprint(w) {
		e.t.Errorf("aturan %s: temuan %v, harapan %v", kode, got, w)
	}
}

func tahunLalu(n int) string { return time.Now().AddDate(-n, 0, -3).Format("2006-01-02") }

func TestKualitasNIKDanKKSementara(t *testing.T) {
	e := newEnv(t)
	normal := e.orang("Normal", "L", "1980-01-01", nil)
	sementara := e.orang("Tanpa NIK", "L", "1980-01-01", map[string]any{"nik": "0000000000000011"})
	mati := e.orang("Sudah Mati", "L", "1980-01-01", map[string]any{"nik": "0000000000000012"})
	e.exec("UPDATE penduduk SET status_dasar='mati' WHERE id=$1", mati)
	_ = normal

	e.harapTemuan("nik_sementara", sementara) // yang mati tidak diperiksa
	// NIK sementara bukan juga "NIK tidak cocok tanggal lahir"
	e.harapTemuan("nik_tgl_lahir")

	kk := e.ok("POST", "/keluarga", map[string]any{"no_kk": "0000000000000099", "wilayah_id": e.RT, "kepala_penduduk_id": normal}, 201).ID()
	e.harapTemuan("kk_sementara", kk)
}

func TestKualitasNIKTidakCocokTanggalLahir(t *testing.T) {
	e := newEnv(t)
	cocokL := e.orang("Laki Cocok", "L", "1980-01-05", nil)      // 05
	cocokP := e.orang("Perempuan Cocok", "P", "1982-02-07", nil) // 47
	salahTgl := e.orang("Salah Tanggal", "L", "1980-01-05", map[string]any{"nik": "3201019999800001"})
	salahJK := e.orang("Salah JK", "P", "1982-02-07", map[string]any{"nik": "3201010702820002"}) // perempuan tetapi tanggal tanpa +40
	_, _ = cocokL, cocokP
	e.harapTemuan("nik_tgl_lahir", salahTgl, salahJK)
}

func TestKualitasGandaDiduga(t *testing.T) {
	e := newEnv(t)
	a := e.orang("Budi Santoso", "L", "1980-01-01", map[string]any{"nik": "3201010101800001"})
	b := e.orang("  budi santoso ", "L", "1980-01-01", map[string]any{"nik": "3201010101800002"}) // beda huruf/spasi
	e.orang("Budi Santoso", "P", "1980-01-01", nil)                                               // jenis kelamin beda
	e.orang("Budi Santoso", "L", "1981-01-01", nil)                                               // tanggal lahir beda
	e.harapTemuan("ganda_diduga", a, b)

	// bila salah satu sudah meninggal, bukan lagi dugaan ganda
	e.exec("UPDATE penduduk SET status_dasar='mati' WHERE id=$1", b)
	e.harapTemuan("ganda_diduga")
}

func TestKualitasTanpaWilayahDanKeluarga(t *testing.T) {
	e := newEnv(t)
	lengkap := e.orang("Lengkap", "L", "1980-01-01", nil)
	kk := e.kk(lengkap)
	_ = kk
	tanpaRT := e.orang("Tanpa RT", "L", "1981-01-01", nil)
	e.exec("UPDATE penduduk SET wilayah_id=NULL WHERE id=$1", tanpaRT)
	tanpaKK := e.orang("Tanpa KK", "P", "1982-01-01", nil)

	e.harapTemuan("tanpa_wilayah", tanpaRT)
	e.harapTemuan("tanpa_keluarga", tanpaRT, tanpaKK)
}

func TestKualitasUmurDanIsianTakWajar(t *testing.T) {
	e := newEnv(t)
	// umur_tak_wajar
	tua := e.orang("Sangat Tua", "L", tahunLalu(111), nil)
	e.orang("Tua Wajar", "L", tahunLalu(109), nil)
	e.harapTemuan("umur_tak_wajar", tua)

	// kawin_di_bawah_umur: status 2/3/4 dan umur < 16 (15 tahun = salah, 16 = batas aman)
	kawin15 := e.orang("Kawin 15", "L", tahunLalu(15), map[string]any{"status_kawin": 2})
	e.orang("Kawin 16", "L", tahunLalu(16), map[string]any{"status_kawin": 2})
	e.orang("Belum Kawin 15", "L", tahunLalu(15), map[string]any{"status_kawin": 1})
	e.harapTemuan("kawin_di_bawah_umur", kawin15)

	// pendidikan_tak_wajar
	s1Muda := e.orang("S1 Muda", "L", tahunLalu(18), map[string]any{"pendidikan": 8})
	e.orang("S1 Wajar", "L", tahunLalu(23), map[string]any{"pendidikan": 8})
	sltaMuda := e.orang("SLTA Muda", "L", tahunLalu(13), map[string]any{"pendidikan": 5})
	e.orang("SLTA Wajar", "L", tahunLalu(18), map[string]any{"pendidikan": 5})
	e.harapTemuan("pendidikan_tak_wajar", s1Muda, sltaMuda)

	// anak_bekerja: pekerjaan selain 1 (belum bekerja) dan 3 (pelajar) di bawah 10 tahun
	kerja := e.orang("Anak Kerja", "L", tahunLalu(8), map[string]any{"pekerjaan": 5})
	e.orang("Anak Pelajar", "L", tahunLalu(8), map[string]any{"pekerjaan": 3})
	e.orang("Anak Belum Kerja", "L", tahunLalu(8), map[string]any{"pekerjaan": 1})
	e.orang("Dewasa Kerja", "L", tahunLalu(30), map[string]any{"pekerjaan": 5})
	e.harapTemuan("anak_bekerja", kerja)
}

func TestKualitasHamilTakWajar(t *testing.T) {
	e := newEnv(t)
	lakiHamil := e.orang("Laki Hamil", "L", tahunLalu(30), map[string]any{"hamil": true})
	e.orang("Perempuan Hamil Wajar", "P", tahunLalu(30), map[string]any{"hamil": true})
	anakHamil := e.orang("Anak Hamil", "P", tahunLalu(9), map[string]any{"hamil": true})
	tuaHamil := e.orang("Tua Hamil", "P", tahunLalu(61), map[string]any{"hamil": true})
	e.orang("Tidak Hamil", "L", tahunLalu(30), nil)
	e.harapTemuan("hamil_tak_wajar", lakiHamil, anakHamil, tuaHamil)
}

func TestKualitasOrangTua(t *testing.T) {
	e := newEnv(t)
	ayah := e.orang("Budi Santoso", "L", "1975-01-01", nil)
	ibu := e.orang("Siti Aminah", "P", "1978-01-01", nil)
	kk := e.kk(ayah)
	e.anggota(kk, ibu, 3)

	cocok := e.orang("Anak Cocok", "L", tahunLalu(5), map[string]any{"nama_ayah": "BUDI SANTOSO", "nama_ibu": "siti aminah"})
	e.anggota(kk, cocok, 4)
	cocokSebagian := e.orang("Anak Tiri", "L", tahunLalu(6), map[string]any{"nama_ayah": "Orang Lain", "nama_ibu": "Siti Aminah"})
	e.anggota(kk, cocokSebagian, 4)
	tidakCocok := e.orang("Anak Salah", "L", tahunLalu(7), map[string]any{"nama_ayah": "Orang Lain", "nama_ibu": "Ibu Lain"})
	e.anggota(kk, tidakCocok, 4)
	satuKosong := e.orang("Anak Ibu Saja", "L", tahunLalu(8), map[string]any{"nama_ibu": "Ibu Lain"})
	e.anggota(kk, satuKosong, 4)

	// hanya nama yang terisi lengkap dan tidak cocok sama sekali yang ditandai
	e.harapTemuan("ortu_tak_cocok", tidakCocok)

	// anak_tanpa_ortu: di bawah 18 tahun dengan ayah & ibu sama-sama kosong
	tanpaOrtu := e.orang("Anak Yatim", "P", tahunLalu(10), nil)
	e.orang("Dewasa Tanpa Ortu", "P", tahunLalu(40), nil)
	e.harapTemuan("anak_tanpa_ortu", tanpaOrtu)
}

func TestKualitasKepalaDiBawahUmur(t *testing.T) {
	e := newEnv(t)
	muda := e.orang("Kepala Muda", "L", tahunLalu(16), nil)
	e.kk(muda)
	dewasa := e.orang("Kepala Dewasa", "L", tahunLalu(30), nil)
	e.kk(dewasa)
	e.harapTemuan("kepala_di_bawah_umur", muda)
}

func TestKualitasAturanKeluarga(t *testing.T) {
	e := newEnv(t)

	// KK sehat: kepala hidup, anak jauh lebih muda, satu suami
	sehatKepala := e.orang("Sehat Kepala", "L", "1970-01-01", nil)
	sehat := e.kk(sehatKepala)
	anak := e.orang("Sehat Anak", "L", "2000-01-01", nil)
	e.anggota(sehat, anak, 4)

	// kk_tanpa_kepala: kepala meninggal tetapi masih ada anggota hidup
	k1 := e.orang("Kepala Wafat", "L", "1950-01-01", nil)
	tanpaKepala := e.kk(k1)
	a1 := e.orang("Anggota Hidup", "P", "1980-01-01", nil)
	e.anggota(tanpaKepala, a1, 3)
	e.exec("UPDATE penduduk SET status_dasar='mati' WHERE id=$1", k1)

	// kk_kosong: semua anggota tidak hidup (dan bukan "tanpa kepala")
	k2 := e.orang("Sendirian", "L", "1950-01-01", nil)
	kosong := e.kk(k2)
	e.exec("UPDATE penduduk SET status_dasar='pindah' WHERE id=$1", k2)

	// kk_beda_wilayah: RT anggota berbeda dengan RT KK
	k3 := e.orang("Kepala RT", "L", "1960-01-01", nil)
	bedaWil := e.kk(k3)
	rt2 := e.wilayahRT("07", "07")
	e.exec("UPDATE penduduk SET wilayah_id=$1 WHERE id=$2", rt2, k3)

	// kk_suami_ganda
	k4 := e.orang("Kepala Istri", "P", "1960-01-01", nil)
	suamiGanda := e.kk(k4)
	s1 := e.orang("Suami Satu", "L", "1958-01-01", nil)
	s2 := e.orang("Suami Dua", "L", "1959-01-01", nil)
	e.anggota(suamiGanda, s1, 2)
	e.anggota(suamiGanda, s2, 2)

	// kk_anak_lebih_tua: anak hanya 11 tahun lebih muda dari kepala
	k5 := e.orang("Kepala Sebaya", "L", "1980-06-01", nil)
	sebaya := e.kk(k5)
	a5 := e.orang("Anak Sebaya", "L", "1991-06-01", nil)
	e.anggota(sebaya, a5, 4)

	e.harapTemuan("kk_tanpa_kepala", tanpaKepala)
	e.harapTemuan("kk_kosong", kosong)
	e.harapTemuan("kk_beda_wilayah", bedaWil)
	e.harapTemuan("kk_suami_ganda", suamiGanda)
	e.harapTemuan("kk_anak_lebih_tua", sebaya)
	e.harapTemuan("kk_sementara")
	_ = sehat
}

func TestKualitasRingkasanDanPaginasi(t *testing.T) {
	e := newEnv(t)
	for i := 0; i < 30; i++ {
		e.orang(fmt.Sprintf("Sementara %02d", i), "L", "1980-01-01", map[string]any{"nik": fmt.Sprintf("00000000000001%02d", i)})
	}
	var rg struct {
		Data []struct {
			Kode    string `json:"kode"`
			Tingkat string `json:"tingkat"`
			Entitas string `json:"entitas"`
			Jumlah  int    `json:"jumlah"`
		} `json:"data"`
	}
	e.ok("GET", "/kualitas?fresh=1", nil, 200).JSON(&rg)
	if len(rg.Data) < 15 {
		t.Fatalf("ringkasan hanya %d aturan", len(rg.Data))
	}
	jml := map[string]int{}
	for _, r := range rg.Data {
		jml[r.Kode] = r.Jumlah
		if r.Tingkat != "error" && r.Tingkat != "warn" && r.Tingkat != "info" {
			t.Errorf("%s: tingkat %q", r.Kode, r.Tingkat)
		}
	}
	if jml["nik_sementara"] != 30 {
		t.Errorf("jumlah nik_sementara = %d, harapan 30", jml["nik_sementara"])
	}

	var p1, p2 temuan
	e.ok("GET", "/kualitas/nik_sementara?page=1", nil, 200).JSON(&p1)
	e.ok("GET", "/kualitas/nik_sementara?page=2", nil, 200).JSON(&p2)
	if p1.Total != 30 || len(p1.Data) != p1.Size || len(p2.Data) != 30-p1.Size {
		t.Errorf("paginasi: total=%d hal1=%d hal2=%d size=%d", p1.Total, len(p1.Data), len(p2.Data), p1.Size)
	}
	seen := map[int64]bool{}
	for _, d := range append(p1.Data, p2.Data...) {
		if seen[d.ID] {
			t.Errorf("id %d muncul di dua halaman", d.ID)
		}
		seen[d.ID] = true
	}
	// kode tak dikenal
	e.ok("GET", "/kualitas/tidak_ada", nil, 404)
}

func TestKualitasTerisolasiAntarDesaDanHakAkses(t *testing.T) {
	e1 := newEnv(t)
	e2 := newEnv(t)
	e1.orang("Sementara Desa Satu", "L", "1980-01-01", map[string]any{"nik": "0000000000000201"})
	e2.harapTemuan("nik_sementara") // desa 2 bersih
	e1.harapTemuan("nik_sementara", int64(scalar[int64](e1, "SELECT id FROM penduduk WHERE nik='0000000000000201'")))

	// Operator bawaan boleh melihat (mengikuti hak modul Penduduk)
	op := newEnvGrup(t, "Operator", true)
	op.ok("GET", "/kualitas", nil, 200)
}

func TestKualitasHanyaMembaca(t *testing.T) {
	e := newEnv(t)
	e.orang("Sementara", "L", "1980-01-01", map[string]any{"nik": "0000000000000301"})
	before := scalar[time.Time](e, "SELECT max(updated_at) FROM penduduk")
	e.ok("GET", "/kualitas?fresh=1", nil, 200)
	e.ok("GET", "/kualitas/nik_sementara", nil, 200)
	if after := scalar[time.Time](e, "SELECT max(updated_at) FROM penduduk"); !after.Equal(before) {
		t.Error("pemeriksaan kualitas mengubah data")
	}
	if n := scalar[int](e, "SELECT count(*) FROM audit_log WHERE aksi NOT IN ('create')"); n != 0 {
		t.Errorf("pemeriksaan menulis %d baris audit", n)
	}
}
