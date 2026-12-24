package integration

import (
	"fmt"
	"testing"
)

type usulanRow struct {
	ID     int64  `json:"id"`
	Nama   string `json:"nama"`
	Status string `json:"status"`
	Kode   int    `json:"kode"`
	Jumlah int    `json:"jumlah"`
}

func (e *Env) pekerjaanDari(id int64) (kode int, lain *string) {
	e.t.Helper()
	var l *string
	err := shared.admin.QueryRow(e.ctx(), "SELECT p.pekerjaan, d.pekerjaan_lain FROM penduduk p JOIN penduduk_detail d ON d.penduduk_id=p.id WHERE p.id=$1", id).Scan(&kode, &l)
	if err != nil {
		e.t.Fatal(err)
	}
	return kode, l
}

func TestPekerjaanLainnyaWajibKeterangan(t *testing.T) {
	e := newEnv(t)
	in := map[string]any{"nik": nikBaru(mustTgl("1990-01-01"), "L"), "nama": "Tanpa Ket", "jenis_kelamin": "L", "tanggal_lahir": "1990-01-01", "status_tinggal": "tetap", "wilayah_id": e.RT, "pekerjaan": 29}
	e.ok("POST", "/penduduk", in, 422)
	// kode tambahan yang belum ada ditolak
	in["pekerjaan"], in["pekerjaan_lain"] = 100, nil
	e.ok("POST", "/penduduk", in, 422)
}

func TestPekerjaanUsulanSetujuiDanTolak(t *testing.T) {
	e := newEnv(t)
	a := e.orang("Pembuat Kerupuk A", "L", "1985-05-05", map[string]any{"pekerjaan": 29, "pekerjaan_lain": "  Pembuat   kerupuk "})
	b := e.orang("Pembuat Kerupuk B", "P", "1986-06-06", map[string]any{"pekerjaan": 29, "pekerjaan_lain": "pembuat kerupuk"})
	c := e.orang("Dukun Tolak", "L", "1970-01-01", map[string]any{"pekerjaan": 29, "pekerjaan_lain": "Dukun"})
	d := e.orang("Petani", "L", "1980-01-01", map[string]any{"pekerjaan": 8, "pekerjaan_lain": "diabaikan"})
	if k, l := e.pekerjaanDari(d); k != 8 || l != nil {
		t.Fatalf("pekerjaan baku harus mengosongkan keterangan: %d %v", k, l)
	}

	var ant []usulanRow
	e.ok("GET", "/pekerjaan/usulan", nil, 200).JSON(&ant)
	if len(ant) != 2 {
		t.Fatalf("antrean: %+v", ant)
	}
	var kerupuk, dukun usulanRow
	for _, u := range ant {
		if u.Nama == "Pembuat kerupuk" {
			kerupuk = u
		} else if u.Nama == "Dukun" {
			dukun = u
		}
	}
	if kerupuk.ID == 0 || kerupuk.Jumlah != 2 || dukun.ID == 0 || dukun.Jumlah != 1 {
		t.Fatalf("antrean tidak sesuai: %+v", ant)
	}

	// setujui (nama dirapikan) -> kedua penduduk pindah ke kode baru
	var r struct {
		Kode     int `json:"kode"`
		Penduduk int `json:"penduduk"`
	}
	e.ok("POST", fmt.Sprintf("/pekerjaan/usulan/%d/setujui", kerupuk.ID), map[string]any{"nama": "Pembuat Kerupuk"}, 200).JSON(&r)
	if r.Kode < 100 || r.Penduduk != 2 {
		t.Fatalf("hasil setujui: %+v", r)
	}
	for _, id := range []int64{a, b} {
		if k, l := e.pekerjaanDari(id); k != r.Kode || l != nil {
			t.Fatalf("penduduk %d: pekerjaan %d ket %v", id, k, l)
		}
	}
	e.ok("POST", fmt.Sprintf("/pekerjaan/usulan/%d/setujui", kerupuk.ID), nil, 409) // sudah diputuskan

	// muncul di pilihan; penduduk baru bisa memakai kode itu atau mengetik teks yang sama
	var pil []struct {
		Kode int    `json:"kode"`
		Nama string `json:"nama"`
	}
	e.ok("GET", "/pekerjaan/disetujui", nil, 200).JSON(&pil)
	if len(pil) != 1 || pil[0].Kode != r.Kode || pil[0].Nama != "Pembuat Kerupuk" {
		t.Fatalf("pilihan: %+v", pil)
	}
	f := e.orang("Pakai Kode", "L", "1991-01-01", map[string]any{"pekerjaan": r.Kode})
	g := e.orang("Ketik Sama", "L", "1992-01-01", map[string]any{"pekerjaan": 29, "pekerjaan_lain": "PEMBUAT KERUPUK"})
	for _, id := range []int64{f, g} {
		if k, l := e.pekerjaanDari(id); k != r.Kode || l != nil {
			t.Fatalf("penduduk %d: pekerjaan %d ket %v", id, k, l)
		}
	}

	// tolak -> penduduk tetap "Lainnya" + keterangan
	e.ok("POST", fmt.Sprintf("/pekerjaan/usulan/%d/tolak", dukun.ID), map[string]any{"alasan": "bukan pekerjaan"}, 204)
	if k, l := e.pekerjaanDari(c); k != 29 || l == nil || *l != "Dukun" {
		t.Fatalf("setelah ditolak: %d %v", k, l)
	}
	var tolak []usulanRow
	e.ok("GET", "/pekerjaan/usulan?status=ditolak", nil, 200).JSON(&tolak)
	if len(tolak) != 1 || tolak[0].Nama != "Dukun" {
		t.Fatalf("daftar ditolak: %+v", tolak)
	}
}

func TestPekerjaanHanyaAdministrator(t *testing.T) {
	e := newEnvLevel(t, 2)
	e.ok("GET", "/pekerjaan/usulan", nil, 403)
	e.ok("POST", "/pekerjaan/usulan/1/setujui", nil, 403)
	e.ok("GET", "/pekerjaan/disetujui", nil, 200) // pembaca penduduk boleh melihat pilihan
}
