package integration

import (
	"fmt"
	"testing"
)

type auditList struct {
	Data []struct {
		Aksi      string         `json:"aksi"`
		Entitas   string         `json:"entitas"`
		EntitasID string         `json:"entitas_id"`
		User      string         `json:"user"`
		Label     *string        `json:"label"`
		Data      map[string]any `json:"data"`
	} `json:"data"`
	Total int `json:"total"`
}

func TestPendudukDibuatDanDiubahTercatatSebagaiDiff(t *testing.T) {
	e := newEnv(t)
	id := e.orang("Budi Santoso", "L", "1980-01-01", nil)

	au := e.auditRows("penduduk", id)
	if len(au) != 1 || au[0].Aksi != "create" {
		t.Fatalf("setelah dibuat: audit = %+v", au)
	}

	// Ubah nama + isi paspor (kolom sensitif terenkripsi) + kata sandi.
	body := map[string]any{
		"nik": scalar[string](e, "SELECT nik FROM penduduk WHERE id=$1", id), "nama": "Budi S.", "jenis_kelamin": "L", "tanggal_lahir": "1980-01-01",
		"status_tinggal": "tetap", "wilayah_id": e.RT, "dokumen_paspor": "X1234567", "kata_sandi": "rahasia-banget",
	}
	e.ok("PUT", fmt.Sprintf("/penduduk/%d", id), body, 204)

	au = e.auditRows("penduduk", id)
	if len(au) != 2 || au[1].Aksi != "update" {
		t.Fatalf("setelah diubah: audit = %+v", au)
	}
	lama := au[1].Data["lama"].(map[string]any)
	baru := au[1].Data["baru"].(map[string]any)
	if lama["nama"] != "Budi Santoso" || baru["nama"] != "Budi S." {
		t.Errorf("diff nama = %v → %v", lama["nama"], baru["nama"])
	}
	if lama["dokumen_paspor"] != "***" || baru["dokumen_paspor"] != "***" {
		t.Errorf("paspor harus ditutup: %v → %v", lama["dokumen_paspor"], baru["dokumen_paspor"])
	}
	for _, k := range []string{"password_hash", "updated_at"} {
		if _, ok := lama[k]; ok {
			t.Errorf("kolom %s tidak boleh masuk audit", k)
		}
		if _, ok := baru[k]; ok {
			t.Errorf("kolom %s tidak boleh masuk audit", k)
		}
	}
	// tidak ada nilai rahasia (paspor/kata sandi) di mana pun pada baris audit
	raw := scalar[string](e, "SELECT data::text FROM audit_log WHERE entitas='penduduk' AND entitas_id=$1 AND aksi='update'", fmt.Sprint(id))
	for _, secret := range []string{"X1234567", "rahasia-banget", "$2a$"} {
		if contains(raw, secret) {
			t.Errorf("audit membocorkan %q: %s", secret, raw)
		}
	}
	// hanya kolom yang berubah: NIK & tanggal lahir tidak ikut
	if _, ok := lama["nik"]; ok {
		t.Errorf("nik tidak berubah tetapi tercatat: %v", lama)
	}
}

func contains(s, sub string) bool {
	return len(sub) > 0 && len(s) >= len(sub) && (func() bool {
		for i := 0; i+len(sub) <= len(s); i++ {
			if s[i:i+len(sub)] == sub {
				return true
			}
		}
		return false
	})()
}

func TestUbahPendudukTanpaPerubahanTidakMencatat(t *testing.T) {
	e := newEnv(t)
	id := e.orang("Budi", "L", "1980-01-01", nil)
	body := map[string]any{
		"nik": scalar[string](e, "SELECT nik FROM penduduk WHERE id=$1", id), "nama": "Budi", "jenis_kelamin": "L", "tanggal_lahir": "1980-01-01",
		"status_tinggal": "tetap", "wilayah_id": e.RT,
	}
	e.ok("PUT", fmt.Sprintf("/penduduk/%d", id), body, 204)
	if got := len(e.auditRows("penduduk", id)); got != 1 { // hanya 'create'
		t.Errorf("audit = %d, harapan 1", got)
	}
}

func TestAuditListFilterDanLabel(t *testing.T) {
	e := newEnv(t)
	a := e.orang("Budi", "L", "1980-01-01", nil)
	b := e.orang("Siti", "P", "1982-02-02", nil)
	kk := e.kk(a)
	e.ok("PUT", fmt.Sprintf("/keluarga/%d", kk), map[string]any{"no_kk": noKKBaru(), "wilayah_id": e.RT, "alamat": "X"}, 204)
	_ = b

	var all auditList
	e.ok("GET", "/audit", nil, 200).JSON(&all)
	if all.Total != 3 { // 2x create penduduk + 1x update keluarga
		t.Fatalf("total = %d, harapan 3", all.Total)
	}
	var kel auditList
	e.ok("GET", "/audit?entitas=keluarga", nil, 200).JSON(&kel)
	if kel.Total != 1 || kel.Data[0].Aksi != "update" || kel.Data[0].User != "Penguji" {
		t.Errorf("filter entitas=keluarga: %+v", kel)
	}
	var cr auditList
	e.ok("GET", "/audit?aksi=create", nil, 200).JSON(&cr)
	if cr.Total != 2 {
		t.Errorf("filter aksi=create total = %d", cr.Total)
	}
	for _, r := range cr.Data {
		if r.Label == nil || (*r.Label != "Budi" && *r.Label != "Siti") {
			t.Errorf("label penduduk = %v", r.Label)
		}
	}
	var one auditList
	e.ok("GET", fmt.Sprintf("/audit?entitas=penduduk&entitas_id=%d", a), nil, 200).JSON(&one)
	if one.Total != 1 {
		t.Errorf("filter entitas_id total = %d", one.Total)
	}
	// rentang tanggal: besok → kosong; hari ini → ada
	var none auditList
	e.ok("GET", "/audit?dari=2999-01-01", nil, 200).JSON(&none)
	if none.Total != 0 {
		t.Errorf("dari 2999 total = %d", none.Total)
	}
}

func TestAuditDanRiwayatTerisolasiAntarDesa(t *testing.T) {
	e1 := newEnv(t)
	e2 := newEnv(t)
	id1 := e1.orang("Rahasia Desa Satu", "L", "1980-01-01", nil)

	var l2 auditList
	e2.ok("GET", "/audit", nil, 200).JSON(&l2)
	if l2.Total != 0 {
		t.Errorf("desa 2 melihat %d catatan audit desa 1", l2.Total)
	}
	// riwayat penduduk desa 1 diakses dari desa 2: kosong (tidak bocor, bukan error)
	var rw struct {
		Data []any `json:"data"`
	}
	e2.ok("GET", fmt.Sprintf("/penduduk/%d/riwayat", id1), nil, 200).JSON(&rw)
	if len(rw.Data) != 0 {
		t.Errorf("riwayat lintas desa bocor: %v", rw.Data)
	}
	// dan desa 1 tetap melihat miliknya
	var l1 auditList
	e1.ok("GET", "/audit", nil, 200).JSON(&l1)
	if l1.Total != 1 {
		t.Errorf("desa 1 total = %d, harapan 1", l1.Total)
	}
}

func TestMenuAuditHanyaUntukYangBerhak(t *testing.T) {
	op := newEnvGrup(t, "Operator", true) // grup Operator bawaan: tanpa akses modul audit
	op.ok("GET", "/audit", nil, 403)
	// tetapi riwayat per penduduk mengikuti hak modul penduduk (Operator boleh)
	id := op.orang("Budi", "L", "1980-01-01", nil)
	op.ok("GET", fmt.Sprintf("/penduduk/%d/riwayat", id), nil, 200)

	admin := newEnv(t)
	admin.ok("GET", "/audit", nil, 200)
}

type riwayat struct {
	Data []struct {
		Sumber string         `json:"sumber"`
		Kode   int            `json:"kode"`
		Aksi   string         `json:"aksi"`
		User   string         `json:"user"`
		Detail map[string]any `json:"detail"`
	} `json:"data"`
}

func TestRiwayatKeluargaGabunganUrutTerbaru(t *testing.T) {
	e := newEnv(t)
	kepala := e.orang("Budi", "L", "1980-01-01", nil)
	anak := e.orang("Ani", "P", "2010-03-03", nil)
	kk := e.kk(kepala)
	e.anggota(kk, anak, 4)
	e.ok("PUT", fmt.Sprintf("/keluarga/%d", kk), map[string]any{"no_kk": noKKBaru(), "wilayah_id": e.RT, "alamat": "Jl. Mawar"}, 204)

	var r riwayat
	e.ok("GET", fmt.Sprintf("/keluarga/%d/riwayat", kk), nil, 200).JSON(&r)
	// 2 peristiwa keluarga (baru, anggota masuk) + 1 peristiwa No. KK + 1 audit update
	if len(r.Data) != 4 {
		t.Fatalf("riwayat = %d entri, harapan 4: %+v", len(r.Data), r.Data)
	}
	var audits, keluargaEv int
	for _, it := range r.Data {
		switch it.Sumber {
		case "audit":
			audits++
			if it.Aksi != "update" {
				t.Errorf("aksi audit = %q", it.Aksi)
			}
		case "keluarga":
			keluargaEv++
		default:
			t.Errorf("sumber tak terduga %q", it.Sumber)
		}
		if it.User != "Penguji" {
			t.Errorf("user = %q", it.User)
		}
	}
	if audits != 1 || keluargaEv != 3 {
		t.Errorf("audit=%d keluarga=%d, harapan 1 dan 3", audits, keluargaEv)
	}
	// nama anggota ikut pada peristiwa anggota masuk
	for _, it := range r.Data {
		if it.Sumber == "keluarga" && it.Kode == 2 && it.Detail["nama"] != "Ani" {
			t.Errorf("detail anggota masuk = %v", it.Detail)
		}
	}
}

func TestRiwayatPendudukMemuatPeristiwaKeluargaDanAudit(t *testing.T) {
	e := newEnv(t)
	kepala := e.orang("Budi", "L", "1980-01-01", nil)
	e.kk(kepala)
	var r riwayat
	e.ok("GET", fmt.Sprintf("/penduduk/%d/riwayat", kepala), nil, 200).JSON(&r)
	sum := map[string]int{}
	for _, it := range r.Data {
		sum[it.Sumber]++
	}
	if sum["audit"] != 1 || sum["keluarga"] != 1 {
		t.Errorf("sumber = %v, harapan 1 audit + 1 keluarga", sum)
	}
}
