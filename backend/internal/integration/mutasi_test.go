package integration

import (
	"fmt"
	"testing"
	"time"

	"github.com/erakependudukan/backend/internal/domain"
)

func (e *Env) logPenduduk(pid int64) []int {
	e.t.Helper()
	rows, err := shared.deps.DB.Query(e.ctx(), "SELECT kode_peristiwa FROM log_penduduk WHERE penduduk_id=$1 ORDER BY id", pid)
	if err != nil {
		e.t.Fatal(err)
	}
	defer rows.Close()
	var out []int
	for rows.Next() {
		var k int
		if err := rows.Scan(&k); err != nil {
			e.t.Fatal(err)
		}
		out = append(out, k)
	}
	return out
}

func (e *Env) statusDasar(pid int64) string {
	return scalar[string](e, "SELECT status_dasar::text FROM penduduk WHERE id=$1", pid)
}

func hariIni() string { return time.Now().Format("2006-01-02") }

func lahirBody(nik, nama string, kk int64) map[string]any {
	b := map[string]any{"jenis": "lahir", "nik": nik, "nama": nama, "jenis_kelamin": "P", "tanggal_lahir": hariIni()}
	if kk != 0 {
		b["keluarga_id"], b["hubungan_keluarga"] = kk, 4
	}
	return b
}

func TestKelahiranMasukKeKeluargaTercatatDiDuaLog(t *testing.T) {
	e := newEnv(t)
	kepala := e.orang("Budi", "L", "1980-01-01", nil)
	kk := e.kk(kepala)

	body := lahirBody("3201010101260001", "Bayi Baru", kk)
	body["nama_ayah"], body["nama_ibu"] = "Budi", "Siti"
	body["detail"] = map[string]any{"tempat_dilahirkan": 2, "kunci_liar": "x"}
	res := e.ok("POST", "/mutasi/masuk", body, 201)
	var o struct {
		ID    int64 `json:"id"`
		LogID int64 `json:"log_id"`
	}
	res.JSON(&o)

	if got := e.logPenduduk(o.ID); !eqInts(got, []int{domain.PLahir}) {
		t.Errorf("log penduduk = %v", got)
	}
	ev := e.logKeluarga(kk)
	if last := ev[len(ev)-1]; last.Kode != domain.PKAnggotaMasuk {
		t.Errorf("log keluarga terakhir = %d", last.Kode)
	}
	if kel := scalar[int64](e, "SELECT keluarga_id FROM penduduk WHERE id=$1", o.ID); kel != kk {
		t.Errorf("keluarga bayi = %d", kel)
	}
	// detail hanya kunci yang diizinkan
	d := scalar[map[string]any](e, "SELECT detail FROM log_penduduk WHERE id=$1", o.LogID)
	if _, ok := d["kunci_liar"]; ok {
		t.Errorf("kunci liar lolos ke detail: %v", d)
	}
	if v, _ := d["tempat_dilahirkan"].(float64); v != 2 {
		t.Errorf("detail sah hilang: %v", d)
	}
}

func TestKelahiranNIKKembarDitolakTanpaSisa(t *testing.T) {
	e := newEnv(t)
	e.ok("POST", "/mutasi/masuk", lahirBody("3201010101260002", "A", 0), 201)
	before := scalar[int](e, "SELECT count(*) FROM log_penduduk")
	e.ok("POST", "/mutasi/masuk", lahirBody("3201010101260002", "B", 0), 409)
	if after := scalar[int](e, "SELECT count(*) FROM log_penduduk"); after != before {
		t.Errorf("log bertambah %d→%d pada permintaan ditolak", before, after)
	}
	if n := scalar[int](e, "SELECT count(*) FROM penduduk WHERE nama='B'"); n != 0 {
		t.Errorf("penduduk B tersimpan walau ditolak")
	}
}

func TestMasukValidasi(t *testing.T) {
	e := newEnv(t)
	cases := map[string]map[string]any{
		"jenis salah":    {"jenis": "x", "nik": "3201010101260003", "nama": "A", "jenis_kelamin": "L", "tanggal_lahir": "2020-01-01"},
		"nik pendek":     {"jenis": "lahir", "nik": "123", "nama": "A", "jenis_kelamin": "L", "tanggal_lahir": "2020-01-01"},
		"lahir di depan": {"jenis": "lahir", "nik": "3201010101260004", "nama": "A", "jenis_kelamin": "L", "tanggal_lahir": "2999-01-01"},
		"kk tanpa shdk":  {"jenis": "lahir", "nik": "3201010101260005", "nama": "A", "jenis_kelamin": "L", "tanggal_lahir": "2020-01-01", "keluarga_id": 1},
	}
	for name, body := range cases {
		if r := e.do("POST", "/mutasi/masuk", body); r.Code != 422 {
			t.Errorf("%s: kode %d, harapan 422 (%s)", name, r.Code, r.Body)
		}
	}
}

func statusBody(pid int64, kode int, tgl string) map[string]any {
	return map[string]any{"penduduk_id": pid, "kode_peristiwa": kode, "tgl_peristiwa": tgl}
}

func TestKepalaMeninggalMenulisLogKeluargaDanTidakBisaDuaKali(t *testing.T) {
	e := newEnv(t)
	kepala := e.orang("Budi", "L", "1950-01-01", nil)
	istri := e.orang("Siti", "P", "1955-01-01", nil)
	kk := e.kk(kepala)
	e.anggota(kk, istri, 3)

	e.ok("POST", "/mutasi/status", statusBody(kepala, domain.PMati, hariIni()), 201)
	if s := e.statusDasar(kepala); s != "mati" {
		t.Fatalf("status = %s", s)
	}
	ev := e.logKeluarga(kk)
	if last := ev[len(ev)-1]; last.Kode != domain.PKKepalaMati {
		t.Errorf("log keluarga terakhir = %d, harapan kepala mati", last.Kode)
	}
	if got := e.logPenduduk(kepala); !eqInts(got, []int{domain.PMati}) {
		t.Errorf("log penduduk = %v", got)
	}
	// dua kali -> 409, tidak menambah log
	e.ok("POST", "/mutasi/status", statusBody(kepala, domain.PMati, hariIni()), 409)
	if got := len(e.logPenduduk(kepala)); got != 1 {
		t.Errorf("log penduduk = %d setelah ditolak", got)
	}
	// bukan kepala: istri pindah tidak menulis log keluarga
	before := len(e.logKeluarga(kk))
	e.ok("POST", "/mutasi/status", statusBody(istri, domain.PPindahKeluar, hariIni()), 201)
	if after := len(e.logKeluarga(kk)); after != before {
		t.Errorf("log keluarga %d→%d untuk anggota biasa", before, after)
	}
}

func TestPeristiwaSebelumLahirDanKodeSalahDitolak(t *testing.T) {
	e := newEnv(t)
	p := e.orang("Budi", "L", "1980-01-01", nil)
	e.ok("POST", "/mutasi/status", statusBody(p, domain.PMati, "1970-01-01"), 422) // sebelum lahir
	e.ok("POST", "/mutasi/status", statusBody(p, domain.PLahir, hariIni()), 422)   // bukan peristiwa status
	e.ok("POST", "/mutasi/status", statusBody(p, domain.PMati, "2999-01-01"), 422) // masa depan
	e.ok("POST", "/mutasi/status", statusBody(999999, domain.PMati, hariIni()), 404)
	if s := e.statusDasar(p); s != "hidup" {
		t.Errorf("status = %s setelah semua ditolak", s)
	}
}

func TestBatalkanPeristiwaMengembalikanHidupDanMencatatAudit(t *testing.T) {
	e := newEnv(t)
	kepala := e.orang("Budi", "L", "1950-01-01", nil)
	kk := e.kk(kepala)
	e.ok("POST", "/mutasi/status", statusBody(kepala, domain.PMati, hariIni()), 201)

	e.ok("DELETE", fmt.Sprintf("/mutasi/status/%d", kepala), nil, 204)

	if s := e.statusDasar(kepala); s != "hidup" {
		t.Errorf("status = %s, harapan hidup", s)
	}
	if got := e.logPenduduk(kepala); len(got) != 0 {
		t.Errorf("log penduduk tersisa %v", got)
	}
	for _, k := range e.logKeluarga(kk) {
		if k.Kode == domain.PKKepalaMati {
			t.Error("log kepala mati tidak ikut dibatalkan")
		}
	}
	au := e.auditRows("penduduk", kepala)
	var found bool
	for _, a := range au {
		if a.Aksi == "batal_peristiwa" {
			found = true
			if k, _ := a.Data["kode_peristiwa"].(float64); k != domain.PMati {
				t.Errorf("snapshot kode = %v", a.Data["kode_peristiwa"])
			}
		}
	}
	if !found {
		t.Errorf("audit batal_peristiwa tidak ada: %+v", au)
	}
	// batal untuk yang sudah hidup -> 409; dan bisa dicatat lagi
	e.ok("DELETE", fmt.Sprintf("/mutasi/status/%d", kepala), nil, 409)
	e.ok("POST", "/mutasi/status", statusBody(kepala, domain.PPindahKeluar, hariIni()), 201)
}

func TestDaftarMutasiFilter(t *testing.T) {
	e := newEnv(t)
	a := e.orang("Aman", "L", "1950-01-01", nil)
	b := e.orang("Bima", "L", "1951-01-01", nil)
	e.ok("POST", "/mutasi/status", statusBody(a, domain.PMati, hariIni()), 201)
	e.ok("POST", "/mutasi/status", statusBody(b, domain.PPindahKeluar, hariIni()), 201)

	var res struct {
		Total int `json:"total"`
		Data  []struct {
			Nama string `json:"nama"`
		} `json:"data"`
	}
	e.ok("GET", "/mutasi", nil, 200).JSON(&res)
	if res.Total != 2 {
		t.Errorf("total = %d", res.Total)
	}
	e.ok("GET", fmt.Sprintf("/mutasi?kode=%d", domain.PMati), nil, 200).JSON(&res)
	if res.Total != 1 || res.Data[0].Nama != "Aman" {
		t.Errorf("filter kode: %+v", res)
	}
	e.ok("GET", "/mutasi?cari=bima", nil, 200).JSON(&res)
	if res.Total != 1 || res.Data[0].Nama != "Bima" {
		t.Errorf("filter cari: %+v", res)
	}
	e.ok("GET", "/mutasi?dari=2999-01-01", nil, 200).JSON(&res)
	if res.Total != 0 {
		t.Errorf("filter dari: %+v", res)
	}
}

func TestMutasiTerisolasiAntarDesa(t *testing.T) {
	e1 := newEnv(t)
	e2 := newEnv(t)
	p := e1.orang("Budi", "L", "1950-01-01", nil)
	// desa 2 tidak bisa mencatat peristiwa untuk penduduk desa 1
	e2.ok("POST", "/mutasi/status", statusBody(p, domain.PMati, hariIni()), 404)
	if s := e1.statusDasar(p); s != "hidup" {
		t.Errorf("status = %s; desa lain berhasil mengubah", s)
	}
}
