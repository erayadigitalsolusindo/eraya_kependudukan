package integration

import (
	"strconv"
	"testing"
)

type strukturResp struct {
	Unit []struct {
		ID       int64  `json:"id"`
		ParentID int64  `json:"parent_id"`
		Nama     string `json:"nama"`
		Aktif    bool   `json:"aktif"`
	} `json:"unit"`
	Anggota []struct {
		ID      int64  `json:"id"`
		UnitID  int64  `json:"unit_id"`
		Nama    string `json:"nama"`
		Jabatan string `json:"jabatan"`
		Selesai string `json:"selesai"`
	} `json:"anggota"`
}

func (e *Env) struktur(riwayat bool) strukturResp {
	e.t.Helper()
	var s strukturResp
	path := "/struktur"
	if riwayat {
		path += "?riwayat=1"
	}
	e.ok("GET", path, nil, 200).JSON(&s)
	return s
}

func TestStrukturDinamis(t *testing.T) {
	e := newEnv(t)
	var u struct {
		ID int64 `json:"id"`
	}
	e.ok("POST", "/struktur/unit", map[string]any{"nama": "Pengurus RW", "jenis": "Pengurus"}, 201).JSON(&u)
	rw := u.ID
	e.ok("POST", "/struktur/unit", map[string]any{"nama": "", "jenis": "Seksi"}, 422)
	e.ok("POST", "/struktur/unit", map[string]any{"nama": "Salah induk", "parent_id": 999999}, 404)
	e.ok("POST", "/struktur/unit", map[string]any{"nama": "Seksi Keamanan", "parent_id": rw}, 201).JSON(&u)
	keamanan := u.ID
	e.ok("POST", "/struktur/unit", map[string]any{"nama": "Bidang Sosial", "jenis": "Bidang", "parent_id": rw}, 201).JSON(&u)
	sosial := u.ID

	// anggota: ditautkan ke warga (nama otomatis) dan diketik manual
	pid := e.orang("Budi Ketua", "L", "1980-01-01", nil)
	var a struct {
		ID int64 `json:"id"`
	}
	e.ok("POST", "/struktur/anggota", map[string]any{"unit_id": rw, "penduduk_id": pid, "jabatan": "Ketua RW"}, 201).JSON(&a)
	e.ok("POST", "/struktur/anggota", map[string]any{"unit_id": keamanan, "nama": "Pak Satpam", "jabatan": "Koordinator"}, 201).JSON(&a)
	satpam := a.ID
	e.ok("POST", "/struktur/anggota", map[string]any{"unit_id": keamanan, "nama": ""}, 422)
	e.ok("POST", "/struktur/anggota", map[string]any{"unit_id": 999999, "nama": "X"}, 404)

	s := e.struktur(false)
	if len(s.Unit) != 3 || len(s.Anggota) != 2 || s.Anggota[0].Nama == "" {
		t.Fatalf("struktur awal: %+v", s)
	}

	// susunan berubah kapan saja: pindah anggota & pindah unit; lingkaran ditolak
	e.ok("PUT", "/struktur/anggota/"+itoa64(satpam), map[string]any{"unit_id": sosial, "nama": "Pak Satpam", "jabatan": "Anggota"}, 204)
	e.ok("PUT", "/struktur/unit/"+itoa64(rw), map[string]any{"nama": "Pengurus RW", "jenis": "Pengurus", "parent_id": keamanan, "aktif": true}, 409)
	e.ok("PUT", "/struktur/unit/"+itoa64(sosial), map[string]any{"nama": "Bidang Sosial", "jenis": "Bidang", "parent_id": keamanan, "aktif": true}, 204)

	// berhenti: hilang dari susunan aktif, tetap ada di riwayat
	e.ok("POST", "/struktur/anggota/"+itoa64(satpam)+"/berhenti", map[string]any{}, 204)
	e.ok("POST", "/struktur/anggota/"+itoa64(satpam)+"/berhenti", map[string]any{}, 409)
	if s = e.struktur(false); len(s.Anggota) != 1 {
		t.Fatalf("anggota aktif: %+v", s.Anggota)
	}
	if s = e.struktur(true); len(s.Anggota) != 2 {
		t.Fatalf("riwayat: %+v", s.Anggota)
	}

	// hapus unit: ditolak bila masih punya sub-unit/anggota
	e.ok("DELETE", "/struktur/unit/"+itoa64(rw), nil, 409)
	e.ok("DELETE", "/struktur/unit/"+itoa64(sosial), nil, 409)
	e.ok("DELETE", "/struktur/anggota/"+itoa64(satpam), nil, 204)
	e.ok("DELETE", "/struktur/unit/"+itoa64(sosial), nil, 204)
}

func itoa64(n int64) string { return strconv.FormatInt(n, 10) }
