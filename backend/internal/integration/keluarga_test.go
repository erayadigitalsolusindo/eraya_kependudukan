package integration

import (
	"fmt"
	"testing"

	"github.com/erakependudukan/backend/internal/domain"
)

func kodeSeq(ev []kejadian) []int {
	out := make([]int, len(ev))
	for i, k := range ev {
		out[i] = k.Kode
	}
	return out
}

func eqInts(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestKeluargaDibentukDanAnggotaMasuk(t *testing.T) {
	e := newEnv(t)
	kepala := e.orang("Budi", "L", "1980-01-01", nil)
	istri := e.orang("Siti", "P", "1982-02-02", nil)
	kk := e.kk(kepala)
	e.anggota(kk, istri, 3)

	ev := e.logKeluarga(kk)
	if want := []int{domain.PKKeluargaBaru, domain.PKAnggotaMasuk}; !eqInts(kodeSeq(ev), want) {
		t.Fatalf("log keluarga = %v, harapan %v", kodeSeq(ev), want)
	}
	if h, _ := ev[1].Detail["hubungan"].(float64); h != 3 {
		t.Errorf("detail hubungan = %v, harapan 3", ev[1].Detail)
	}
	// kepala tercatat & anggota dalam KK
	if n := scalar[int](e, "SELECT count(*) FROM penduduk WHERE keluarga_id=$1", kk); n != 2 {
		t.Errorf("anggota = %d, harapan 2", n)
	}
}

func TestKeluargaTolakPendudukSudahBerkeluarga(t *testing.T) {
	e := newEnv(t)
	a := e.orang("A", "L", "1980-01-01", nil)
	b := e.orang("B", "P", "1981-01-01", nil)
	kk1, kk2 := e.kk(a), e.kk(b)
	e.ok("POST", fmt.Sprintf("/keluarga/%d/anggota", kk2), map[string]any{"penduduk_id": a, "hubungan_keluarga": 4}, 409)
	// tidak ada log baru pada KK2 selain pembentukan
	if got := len(e.logKeluarga(kk2)); got != 1 {
		t.Errorf("log kk2 = %d, harapan 1", got)
	}
	_ = kk1
}

func TestHubunganDiubahTercatatSekali(t *testing.T) {
	e := newEnv(t)
	kepala := e.orang("Budi", "L", "1980-01-01", nil)
	anak := e.orang("Ani", "P", "2010-03-03", nil)
	kk := e.kk(kepala)
	e.anggota(kk, anak, 4)
	path := fmt.Sprintf("/keluarga/%d/anggota/%d", kk, anak)

	e.ok("PUT", path, map[string]any{"hubungan_keluarga": 6}, 204) // anak -> cucu
	e.ok("PUT", path, map[string]any{"hubungan_keluarga": 6}, 204) // sama: tidak mencatat lagi

	ev := e.logKeluarga(kk)
	if want := []int{domain.PKKeluargaBaru, domain.PKAnggotaMasuk, domain.PKHubunganUbah}; !eqInts(kodeSeq(ev), want) {
		t.Fatalf("log = %v, harapan %v", kodeSeq(ev), want)
	}
	last := ev[2].Detail
	if last["dari"].(float64) != 4 || last["ke"].(float64) != 6 {
		t.Errorf("detail = %v, harapan dari 4 ke 6", last)
	}
}

func TestKepalaBerganti(t *testing.T) {
	e := newEnv(t)
	lama := e.orang("Budi", "L", "1950-01-01", nil)
	baru := e.orang("Joko", "L", "1980-01-01", nil)
	kk := e.kk(lama)
	e.anggota(kk, baru, 4)

	e.ok("PUT", fmt.Sprintf("/keluarga/%d/anggota/%d", kk, baru), map[string]any{"hubungan_keluarga": 1}, 204)

	ev := e.logKeluarga(kk)
	last := ev[len(ev)-1]
	if last.Kode != domain.PKKepalaBerganti {
		t.Fatalf("peristiwa terakhir = %d, harapan kepala berganti", last.Kode)
	}
	if int64(last.Detail["dari"].(float64)) != lama || int64(last.Detail["ke"].(float64)) != baru {
		t.Errorf("detail = %v", last.Detail)
	}
	// tepat satu kepala; kepala lama jadi "lainnya"
	if n := scalar[int](e, "SELECT count(*) FROM penduduk WHERE keluarga_id=$1 AND hubungan_keluarga=1", kk); n != 1 {
		t.Errorf("jumlah kepala = %d", n)
	}
	if h := scalar[int](e, "SELECT hubungan_keluarga FROM penduduk WHERE id=$1", lama); h != domain.SHDKLainnya {
		t.Errorf("kepala lama hubungan = %d, harapan %d", h, domain.SHDKLainnya)
	}
	if k := scalar[int64](e, "SELECT kepala_penduduk_id FROM keluarga WHERE id=$1", kk); k != baru {
		t.Errorf("kepala keluarga = %d, harapan %d", k, baru)
	}
}

func TestKepalaTidakBolehKeluarDanTidakBolehDiturunkan(t *testing.T) {
	e := newEnv(t)
	kepala := e.orang("Budi", "L", "1980-01-01", nil)
	kk := e.kk(kepala)
	e.ok("DELETE", fmt.Sprintf("/keluarga/%d/anggota/%d", kk, kepala), nil, 422)
	e.ok("PUT", fmt.Sprintf("/keluarga/%d/anggota/%d", kk, kepala), map[string]any{"hubungan_keluarga": 4}, 422)
}

func TestUbahKKTercatatDiLogDanAudit(t *testing.T) {
	e := newEnv(t)
	kepala := e.orang("Budi", "L", "1980-01-01", nil)
	kk := e.kk(kepala)
	rt2 := e.wilayahRT("02", "02")
	lamaNo := scalar[string](e, "SELECT no_kk FROM keluarga WHERE id=$1", kk)
	baruNo := noKKBaru()

	e.ok("PUT", fmt.Sprintf("/keluarga/%d", kk), map[string]any{"no_kk": baruNo, "wilayah_id": rt2, "alamat": "Jl. Baru"}, 204)

	ev := e.logKeluarga(kk)
	if want := []int{domain.PKKeluargaBaru, domain.PKPindahWilayah, domain.PKNoKKUbah}; !eqInts(kodeSeq(ev), want) {
		t.Fatalf("log = %v, harapan %v", kodeSeq(ev), want)
	}
	if ev[2].Detail["dari"] != lamaNo || ev[2].Detail["ke"] != baruNo {
		t.Errorf("detail no_kk = %v", ev[2].Detail)
	}
	// anggota ikut pindah wilayah
	if w := scalar[int](e, "SELECT wilayah_id FROM penduduk WHERE id=$1", kepala); w != rt2 {
		t.Errorf("wilayah kepala = %d, harapan %d", w, rt2)
	}
	// audit: hanya kolom berubah
	au := e.auditRows("keluarga", kk)
	if len(au) != 1 || au[0].Aksi != "update" {
		t.Fatalf("audit = %+v", au)
	}
	lama := au[0].Data["lama"].(map[string]any)
	baru := au[0].Data["baru"].(map[string]any)
	for _, k := range []string{"no_kk", "wilayah_id", "alamat"} {
		if _, ok := lama[k]; !ok {
			t.Errorf("lama tidak memuat %s: %v", k, lama)
		}
	}
	if baru["no_kk"] != baruNo || lama["no_kk"] != lamaNo {
		t.Errorf("nilai lama/baru no_kk salah: %v / %v", lama, baru)
	}
}

func TestUbahKKTanpaPerubahanTidakMencatat(t *testing.T) {
	e := newEnv(t)
	kepala := e.orang("Budi", "L", "1980-01-01", nil)
	kk := e.kk(kepala)
	no := scalar[string](e, "SELECT no_kk FROM keluarga WHERE id=$1", kk)
	e.ok("PUT", fmt.Sprintf("/keluarga/%d", kk), map[string]any{"no_kk": no, "wilayah_id": e.RT, "alamat": ""}, 204)

	if got := len(e.logKeluarga(kk)); got != 1 {
		t.Errorf("log = %d, harapan 1 (hanya pembentukan)", got)
	}
	if got := len(e.auditRows("keluarga", kk)); got != 0 {
		t.Errorf("audit = %d, harapan 0", got)
	}
}

func TestUbahKKNoKKKembarDitolakTanpaJejak(t *testing.T) {
	e := newEnv(t)
	a := e.orang("A", "L", "1980-01-01", nil)
	b := e.orang("B", "L", "1981-01-01", nil)
	kk1, kk2 := e.kk(a), e.kk(b)
	no1 := scalar[string](e, "SELECT no_kk FROM keluarga WHERE id=$1", kk1)
	e.ok("PUT", fmt.Sprintf("/keluarga/%d", kk2), map[string]any{"no_kk": no1, "wilayah_id": e.RT}, 409)
	if got := len(e.auditRows("keluarga", kk2)); got != 0 {
		t.Errorf("audit = %d, transaksi gagal tidak boleh meninggalkan jejak", got)
	}
}

func TestHapusKKMenyimpanSnapshotDanRiwayat(t *testing.T) {
	e := newEnv(t)
	kepala := e.orang("Budi", "L", "1980-01-01", nil)
	kk := e.kk(kepala)
	no := scalar[string](e, "SELECT no_kk FROM keluarga WHERE id=$1", kk)

	e.ok("DELETE", fmt.Sprintf("/keluarga/%d", kk), nil, 204)

	// log_keluarga ikut terhapus (cascade) tetapi tersimpan utuh di audit
	if n := scalar[int](e, "SELECT count(*) FROM log_keluarga WHERE keluarga_id=$1", kk); n != 0 {
		t.Errorf("log_keluarga tersisa %d", n)
	}
	au := e.auditRows("keluarga", kk)
	if len(au) != 1 || au[0].Aksi != "hapus" {
		t.Fatalf("audit = %+v", au)
	}
	if au[0].Data["no_kk"] != no {
		t.Errorf("snapshot no_kk = %v, harapan %s", au[0].Data["no_kk"], no)
	}
	logs, _ := au[0].Data["log"].([]any)
	if len(logs) != 1 {
		t.Errorf("snapshot log = %d entri, harapan 1", len(logs))
	}
	// penduduk tidak ikut terhapus dan terlepas dari KK
	var k *int64
	if err := sharedQuery(e, "SELECT keluarga_id FROM penduduk WHERE id=$1", kepala).Scan(&k); err != nil || k != nil {
		t.Errorf("keluarga_id kepala = %v err=%v, harapan NULL", k, err)
	}
	// KK yang tidak ada -> 404
	e.ok("DELETE", fmt.Sprintf("/keluarga/%d", kk), nil, 404)
}

func TestHapusKKDenganAnggotaDitolak(t *testing.T) {
	e := newEnv(t)
	a := e.orang("A", "L", "1980-01-01", nil)
	b := e.orang("B", "P", "1981-01-01", nil)
	kk := e.kk(a)
	e.anggota(kk, b, 3)
	e.ok("DELETE", fmt.Sprintf("/keluarga/%d", kk), nil, 409)
	if got := len(e.auditRows("keluarga", kk)); got != 0 {
		t.Errorf("audit = %d, penghapusan ditolak tidak boleh tercatat", got)
	}
}
