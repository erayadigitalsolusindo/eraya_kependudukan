package integration

import (
	"fmt"
	"testing"
	"time"
)

type bukuPage struct {
	Data  []map[string]any `json:"data"`
	Total int64            `json:"total"`
}

func (e *Env) buku(path string) bukuPage {
	e.t.Helper()
	var p bukuPage
	e.ok("GET", "/laporan/bumindes/"+path, nil, 200).JSON(&p)
	return p
}

func namaSet(p bukuPage) map[string]bool {
	out := map[string]bool{}
	for _, r := range p.Data {
		out[r["nama"].(string)] = true
	}
	return out
}

func TestBukuIndukFilterStatus(t *testing.T) {
	e := newEnv(t)
	hidup := e.orang("Hidup", "L", "1980-01-01", nil)
	mati := e.orang("Wafat", "L", "1950-01-01", nil)
	_ = hidup
	e.ok("POST", "/mutasi/status", map[string]any{"penduduk_id": mati, "kode_peristiwa": 2, "tgl_peristiwa": hariIni()}, 201)

	if n := namaSet(e.buku("induk")); !n["Hidup"] || n["Wafat"] {
		t.Errorf("default harus hanya yang hidup: %v", n)
	}
	if n := namaSet(e.buku("induk?status=semua")); !n["Hidup"] || !n["Wafat"] {
		t.Errorf("status=semua harus memuat semua: %v", n)
	}
	row := e.buku("induk?status=mati").Data[0]
	if row["tgl_status"] != hariIni() {
		t.Errorf("tgl_status = %v", row["tgl_status"])
	}
	e.ok("GET", "/laporan/bumindes/induk?status=ngawur", nil, 422)
}

func TestBukuRekapKonsisten(t *testing.T) {
	e := newEnv(t)
	e.orang("A", "L", "1980-01-01", nil)
	b := e.orang("B", "P", "1985-01-01", map[string]any{"warga_negara": 2})
	e.ok("POST", "/mutasi/status", map[string]any{"penduduk_id": b, "kode_peristiwa": 3, "tgl_peristiwa": hariIni()}, 201)
	e.ok("POST", "/mutasi/masuk", lahirBody("3201010101260777", "Bayi", 0), 201)

	type w struct{ WNI, WNA struct{ L, P int64 } }
	var r struct {
		Bulan []struct {
			Awal, Akhir w
			Kejadian    map[string]w
		} `json:"bulan"`
		Sekarang w `json:"sekarang"`
	}
	e.ok("GET", fmt.Sprintf("/laporan/bumindes/rekap?tahun=%d", time.Now().Year()), nil, 200).JSON(&r)
	if len(r.Bulan) != 12 {
		t.Fatalf("bulan = %d", len(r.Bulan))
	}
	tot := func(x w) int64 { return x.WNI.L + x.WNI.P + x.WNA.L + x.WNA.P }
	for i, m := range r.Bulan {
		var net int64
		for k, v := range m.Kejadian {
			switch k {
			case "1", "5":
				net += tot(v)
			default:
				net -= tot(v)
			}
		}
		if tot(m.Akhir) != tot(m.Awal)+net {
			t.Errorf("bulan %d: akhir %d != awal %d + net %d", i+1, tot(m.Akhir), tot(m.Awal), net)
		}
		if i > 0 && m.Awal != r.Bulan[i-1].Akhir {
			t.Errorf("bulan %d: awal != akhir bulan lalu", i+1)
		}
	}
	if r.Bulan[11].Akhir != r.Sekarang {
		t.Errorf("akhir Desember %+v != sekarang %+v", r.Bulan[11].Akhir, r.Sekarang)
	}
}

func TestBukuMutasiRentangDanKtpSementara(t *testing.T) {
	e := newEnv(t)
	e.ok("POST", "/mutasi/masuk", lahirBody("3201010101260778", "Lahir Hari Ini", 0), 201)
	var m struct {
		bukuPage
		Ringkasan map[string]struct{ WNI, WNA struct{ L, P int64 } } `json:"ringkasan"`
	}
	e.ok("GET", "/laporan/bumindes/mutasi?dari="+hariIni()+"&sampai="+hariIni(), nil, 200).JSON(&m)
	if m.Total != 1 || m.Ringkasan["1"].WNI.P != 1 {
		t.Errorf("mutasi hari ini: total=%d ringkasan=%+v", m.Total, m.Ringkasan)
	}
	e.ok("GET", "/laporan/bumindes/mutasi?dari=2026-12-31&sampai=2020-01-01", nil, 422)

	e.orang("Dewasa", "L", "1990-01-01", nil)
	e.orang("Anak", "L", fmt.Sprintf("%d-01-01", time.Now().Year()-5), nil)
	if n := namaSet(e.buku("ktp")); !n["Dewasa"] || n["Anak"] {
		t.Errorf("wajib KTP salah: %v", n)
	}

	e.orang("Pendatang", "L", "1991-01-01", map[string]any{"status_tinggal": "sementara"})
	if n := namaSet(e.buku("sementara")); !n["Pendatang"] || n["Dewasa"] {
		t.Errorf("penduduk sementara salah: %v", n)
	}
}

// Buku memuat NIK: hak modul laporan saja tidak cukup, harus juga berhak baca penduduk.
func TestBukuButuhHakPenduduk(t *testing.T) {
	e := newEnvLevel(t, 0) // penduduk level 0
	e.exec("INSERT INTO grup_akses(grup_id, modul_id, level) SELECT u.grup_id, m.id, 1 FROM users u, modul m WHERE u.id=$1 AND m.slug='laporan'", e.UserID)
	e.ok("GET", "/laporan/bumindes/induk", nil, 403)
	e.exec("UPDATE grup_akses SET level=1 WHERE modul_id=(SELECT id FROM modul WHERE slug='penduduk') AND grup_id=(SELECT grup_id FROM users WHERE id=$1)", e.UserID)
	e.ok("GET", "/laporan/bumindes/induk", nil, 200)
}
