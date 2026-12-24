package integration

import (
	"context"
	"fmt"
	"testing"

	"github.com/erakependudukan/backend/internal/tenant"
)

// Instan uji (UTC) dan tanggal hari ini yang benar menurut zona desa:
//
//	16 Okt 15:30Z -> WIB 22:30 (16)  WITA 23:30 (16)  WIT 00:30 (17)
//	16 Okt 20:30Z -> WIB 03:30 (17)  WITA 04:30 (17)  WIT 05:30 (17)   <- dini hari WIB: UTC masih tanggal 16 (bug lama)
const (
	malamWIB   = "2026-10-16T15:30:00Z"
	diniHari   = "2026-10-16T20:30:00Z"
	akhirTahun = "2026-12-31T15:30:00Z" // WIB masih 2026, WIT sudah 1 Jan 2027
	tahunBaru  = "2026-12-31T20:30:00Z" // semua zona sudah 2027
)

var zonaUji = []struct{ nama, zona string }{{"WIB", tenant.WIB}, {"WITA", tenant.WITA}, {"WIT", tenant.WIT}}

func tglLogKeluarga(e *Env, kk int64) string {
	return scalar[string](e, "SELECT tgl_peristiwa::text FROM log_keluarga WHERE keluarga_id=$1 ORDER BY id LIMIT 1", kk)
}

func TestTanggalPeristiwaKeluargaMengikutiZonaDesa(t *testing.T) {
	kasus := []struct {
		iso  string
		want map[string]string
	}{
		{malamWIB, map[string]string{tenant.WIB: "2026-10-16", tenant.WITA: "2026-10-16", tenant.WIT: "2026-10-17"}},
		{diniHari, map[string]string{tenant.WIB: "2026-10-17", tenant.WITA: "2026-10-17", tenant.WIT: "2026-10-17"}},
	}
	for _, k := range kasus {
		for _, z := range zonaUji {
			t.Run(z.nama+"@"+k.iso, func(t *testing.T) {
				setClock(t, k.iso)
				e := newEnvZone(t, z.zona)
				kk := e.kk(e.orang("Budi", "L", "1980-01-01", nil))
				if got := tglLogKeluarga(e, kk); got != k.want[z.zona] {
					t.Errorf("tgl_peristiwa = %s, harapan %s", got, k.want[z.zona])
				}
			})
		}
	}
}

func TestPeristiwaDiniHariWIBTidakSehariLebihAwal(t *testing.T) {
	// regresi inti: 03:30 WIB tanggal 17 sempat tercatat tanggal 16 (tanggal UTC)
	setClock(t, diniHari)
	e := newEnv(t) // WIB (bawaan)
	kepala := e.orang("Budi", "L", "1950-01-01", nil)
	kk := e.kk(kepala)
	e.ok("POST", "/mutasi/status", map[string]any{"penduduk_id": kepala, "kode_peristiwa": 2, "tgl_peristiwa": "2026-10-17"}, 201)

	for _, ev := range []string{
		"SELECT tgl_peristiwa::text FROM log_keluarga WHERE keluarga_id=$1 AND kode_peristiwa=1",
		"SELECT tgl_peristiwa::text FROM log_keluarga WHERE keluarga_id=$1 AND kode_peristiwa=6",
	} {
		if got := scalar[string](e, ev, kk); got != "2026-10-17" {
			t.Errorf("%s = %s, harapan 2026-10-17", ev, got)
		}
	}
	// tanggal lapor yang tidak diisi = hari ini menurut desa
	if got := scalar[string](e, "SELECT tgl_lapor::text FROM log_penduduk WHERE penduduk_id=$1", kepala); got != "2026-10-17" {
		t.Errorf("tgl_lapor default = %s, harapan 2026-10-17", got)
	}
}

func TestMutasiMasukDefaultTanggalMengikutiZona(t *testing.T) {
	setClock(t, malamWIB)
	for _, c := range []struct{ zona, want string }{{tenant.WIB, "2026-10-16"}, {tenant.WITA, "2026-10-16"}, {tenant.WIT, "2026-10-17"}} {
		e := newEnvZone(t, c.zona)
		body := map[string]any{"jenis": "pindah_masuk", "nik": "3201010101900001", "nama": "Pendatang", "jenis_kelamin": "L", "tanggal_lahir": "1990-01-01"}
		res := e.ok("POST", "/mutasi/masuk", body, 201)
		var o struct {
			LogID int64 `json:"log_id"`
		}
		res.JSON(&o)
		got := scalar[[2]string](e, "SELECT ARRAY[tgl_peristiwa::text, tgl_lapor::text] FROM log_penduduk WHERE id=$1", o.LogID)
		if got != [2]string{c.want, c.want} {
			t.Errorf("%s: tgl_peristiwa/tgl_lapor = %v, harapan %s", c.zona, got, c.want)
		}
	}
}

func TestImporTanggalPeristiwaKeluargaMengikutiZona(t *testing.T) {
	setClock(t, malamWIB)
	e := newEnvZone(t, tenant.WIT) // di WIT sudah tanggal 17
	e.ok2("/penduduk/impor", "k.csv", csvStd(keluargaBaris("3201010000000050", wilayahKolom("A", "1", "1"))...), map[string]string{"buat_wilayah": "1"}, 201)
	n := scalar[int](e, "SELECT count(*) FROM log_keluarga WHERE tgl_peristiwa='2026-10-17'")
	if n != 3 {
		t.Errorf("log keluarga ber-tanggal 2026-10-17 = %d, harapan 3 (kepala + 2 anggota)", n)
	}
	if n := scalar[int](e, "SELECT count(*) FROM log_keluarga WHERE tgl_peristiwa<>'2026-10-17'"); n != 0 {
		t.Errorf("ada %d log keluarga bertanggal lain", n)
	}
}

func TestTahunDefaultLaporanMengikutiZona(t *testing.T) {
	cases := []struct {
		iso   string
		zona  string
		tahun int
	}{
		{akhirTahun, tenant.WIB, 2026}, {akhirTahun, tenant.WITA, 2026}, {akhirTahun, tenant.WIT, 2027},
		{tahunBaru, tenant.WIB, 2027}, {tahunBaru, tenant.WITA, 2027}, {tahunBaru, tenant.WIT, 2027},
	}
	for _, c := range cases {
		t.Run(fmt.Sprintf("%s@%s", c.zona, c.iso), func(t *testing.T) {
			setClock(t, c.iso)
			e := newEnvZone(t, c.zona)
			for _, path := range []string{"/kas/ringkasan", "/laporan/mutasi?fresh=1", "/laporan/bumindes/rekap"} {
				var o struct {
					Tahun int `json:"tahun"`
				}
				e.ok("GET", path, nil, 200).JSON(&o)
				if o.Tahun != c.tahun {
					t.Errorf("%s: tahun default %d, harapan %d", path, o.Tahun, c.tahun)
				}
			}
		})
	}
}

// Sesi database untuk request desa memakai zona desa, sehingga current_date/age()/default kolom tanggal di SQL benar;
// koneksi tanpa desa memakai UTC (batas partisi tahunan dibuat dalam UTC). Pool memakai ulang koneksi, jadi
// pengaturan tidak boleh "bocor" dari satu desa ke permintaan berikutnya.
func TestZonaSesiDatabaseTidakBocorAntarPermintaan(t *testing.T) {
	envs := map[string]*Env{}
	for _, z := range zonaUji {
		envs[z.zona] = newEnvZone(t, z.zona)
	}
	// 16 Okt 15:30 UTC dipetakan ke tanggal berbeda tergantung TimeZone sesi
	tgl := map[string]string{tenant.WIB: "2026-10-16", tenant.WITA: "2026-10-16", tenant.WIT: "2026-10-17", "UTC": "2026-10-16"}
	cek := func(ctx context.Context, zona string) {
		t.Helper()
		var tz, d string
		if err := shared.deps.DB.QueryRow(ctx, "SELECT current_setting('TimeZone'), '2026-10-16 15:30:00+00'::timestamptz::date::text").Scan(&tz, &d); err != nil {
			t.Fatal(err)
		}
		if tz != zona || d != tgl[zona] {
			t.Fatalf("TimeZone=%s date=%s; harapan %s / %s", tz, d, zona, tgl[zona])
		}
	}
	urutan := []string{tenant.WIT, "UTC", tenant.WIB, tenant.WITA, tenant.WIT, tenant.WIT, "UTC", tenant.WITA, tenant.WIB, "UTC"}
	for i := 0; i < 5; i++ {
		for _, z := range urutan {
			if z == "UTC" {
				cek(context.Background(), "UTC") // tanpa desa
				continue
			}
			cek(envs[z].ctxZona(), z)
		}
	}
}

// ctxZona: context untuk akses DB langsung yang meniru middleware Tenant (desa + zona).
func (e *Env) ctxZona() context.Context {
	z := scalar[string](e, "SELECT zona_waktu FROM desa WHERE id=$1", e.DesaID)
	return tenant.WithZone(e.ctx(), z)
}

func TestMiddlewareMembacaZonaTerbaruTanpaCache(t *testing.T) {
	setClock(t, malamWIB)
	e := newEnv(t) // WIB: 22:30 tanggal 16
	kk1 := e.kk(e.orang("A", "L", "1980-01-01", nil))
	if got := tglLogKeluarga(e, kk1); got != "2026-10-16" {
		t.Fatalf("WIB = %s", got)
	}
	if _, err := shared.admin.Exec(context.Background(), "UPDATE desa SET zona_waktu='Asia/Jayapura' WHERE id=$1", e.DesaID); err != nil {
		t.Fatal(err)
	}
	kk2 := e.kk(e.orang("B", "L", "1981-01-01", nil))
	if got := tglLogKeluarga(e, kk2); got != "2026-10-17" {
		t.Errorf("setelah pindah ke WIT = %s, harapan 2026-10-17 (zona harus dibaca ulang tiap permintaan)", got)
	}
}

func TestZonaWaktuDesaDibatasiDiDatabase(t *testing.T) {
	e := newEnv(t)
	for _, bad := range []string{"Mars/Olympus", "UTC", "asia/jakarta", "Asia/Tokyo", ""} {
		if _, err := shared.admin.Exec(context.Background(), "UPDATE desa SET zona_waktu=$1 WHERE id=$2", bad, e.DesaID); err == nil {
			t.Errorf("zona %q seharusnya ditolak oleh constraint", bad)
		}
	}
	if z := scalar[string](e, "SELECT zona_waktu FROM desa WHERE id=$1", e.DesaID); z != tenant.WIB {
		t.Errorf("zona setelah percobaan gagal = %s", z)
	}
}

func TestModulDesaZonaWaktu(t *testing.T) {
	sa := newSuper(t)
	mk := func(nama, user string, extra map[string]any) Resp {
		b := map[string]any{"nama_desa": nama, "admin_username": user, "admin_password": "rahasia-banget"}
		for k, v := range extra {
			b[k] = v
		}
		return sa.do("POST", "/desa", b)
	}
	zonaDari := func(id int64) string {
		return scalar[string](sa, "SELECT zona_waktu FROM desa WHERE id=$1", id) // akses owner via tenant 0: tabel desa tanpa RLS
	}
	n := seq.Add(1)

	// bawaan WIB
	id1 := mk("Desa Bawaan", fmt.Sprintf("bw%d", n), nil)
	if id1.Code != 201 {
		t.Fatalf("buat desa: %d %s", id1.Code, id1.Body)
	}
	if z := zonaDari(id1.ID()); z != tenant.WIB {
		t.Errorf("zona bawaan = %s", z)
	}
	// WIT eksplisit
	id2 := mk("Desa Papua", fmt.Sprintf("pp%d", n), map[string]any{"zona_waktu": "Asia/Jayapura"})
	if id2.Code != 201 || zonaDari(id2.ID()) != tenant.WIT {
		t.Fatalf("desa WIT: %d %s", id2.Code, id2.Body)
	}
	// zona tidak sah ditolak dan tidak membuat desa
	before := scalar[int](sa, "SELECT count(*) FROM desa")
	if r := mk("Desa Salah", fmt.Sprintf("sl%d", n), map[string]any{"zona_waktu": "Mars/Olympus"}); r.Code != 422 {
		t.Errorf("zona salah: %d", r.Code)
	}
	if after := scalar[int](sa, "SELECT count(*) FROM desa"); after != before {
		t.Errorf("desa terbentuk walau ditolak: %d -> %d", before, after)
	}
	// ubah zona; kosong = tidak diubah; salah = ditolak
	path := fmt.Sprintf("/desa/%d", id2.ID())
	sa.ok("PUT", path, map[string]any{"nama_desa": "Desa Papua", "zona_waktu": "Asia/Makassar"}, 204)
	if z := zonaDari(id2.ID()); z != tenant.WITA {
		t.Errorf("setelah ubah = %s", z)
	}
	sa.ok("PUT", path, map[string]any{"nama_desa": "Desa Papua Baru"}, 204)
	if z := zonaDari(id2.ID()); z != tenant.WITA {
		t.Errorf("zona berubah saat tidak diisi: %s", z)
	}
	sa.ok("PUT", path, map[string]any{"nama_desa": "Desa Papua", "zona_waktu": "UTC"}, 422)
	if z := zonaDari(id2.ID()); z != tenant.WITA {
		t.Errorf("zona berubah oleh permintaan ditolak: %s", z)
	}
	// daftar desa memuat zona
	var list []struct {
		ID   int64  `json:"id"`
		Zona string `json:"zona_waktu"`
	}
	sa.ok("GET", "/desa", nil, 200).JSON(&list)
	var ketemu bool
	for _, d := range list {
		if d.ID == id2.ID() {
			ketemu = true
			if d.Zona != tenant.WITA {
				t.Errorf("daftar: zona = %s", d.Zona)
			}
		}
	}
	if !ketemu {
		t.Error("desa tidak ada di daftar")
	}
}

func TestSuratBertanggalDanBertahunMenurutZonaDesa(t *testing.T) {
	cases := []struct {
		iso, zona, tanggal string
		tahun              int
	}{
		{diniHari, tenant.WIB, "2026-10-17", 2026}, // dini hari WIB: UTC masih tanggal 16
		{malamWIB, tenant.WIT, "2026-10-17", 2026}, // WIT sudah tanggal 17
		{malamWIB, tenant.WIB, "2026-10-16", 2026},
		{akhirTahun, tenant.WIB, "2026-12-31", 2026}, // WIB masih 2026
		{akhirTahun, tenant.WIT, "2027-01-01", 2027}, // WIT sudah 2027: nomor surat tahun 2027
		{tahunBaru, tenant.WIB, "2027-01-01", 2027},
	}
	for _, c := range cases {
		t.Run(fmt.Sprintf("%s@%s", c.zona, c.iso), func(t *testing.T) {
			setClock(t, c.iso)
			e := newEnvZone(t, c.zona)
			pid := e.orang("Pemohon", "L", "1980-01-01", nil)
			tpl := scalar[int64](e, "SELECT id FROM surat_template WHERE desa_id IS NULL AND aktif ORDER BY id LIMIT 1")
			id := e.ok("POST", "/surat", map[string]any{"template_id": tpl, "penduduk_id": pid}, 201).ID() // tanggal tidak diisi
			if got := scalar[string](e, "SELECT tanggal::text FROM surat_arsip WHERE id=$1", id); got != c.tanggal {
				t.Errorf("tanggal surat = %s, harapan %s", got, c.tanggal)
			}
			if got := scalar[int](e, "SELECT tahun FROM surat_arsip WHERE id=$1", id); got != c.tahun {
				t.Errorf("tahun surat = %d, harapan %d", got, c.tahun)
			}
		})
	}
}
