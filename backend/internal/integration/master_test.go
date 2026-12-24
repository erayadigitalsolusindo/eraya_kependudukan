package integration

import (
	"fmt"
	"testing"
)

type masterItem struct {
	Kode   int    `json:"kode"`
	NamaID string `json:"nama_id"`
	NamaEN string `json:"nama_en"`
	Aktif  bool   `json:"aktif"`
}

func (e *Env) masterList(group string) []masterItem {
	e.t.Helper()
	var m map[string][]masterItem
	e.ok("GET", "/master", nil, 200).JSON(&m)
	return m[group]
}

func TestMasterDataSeedSamaDenganKodeLama(t *testing.T) {
	e := newEnv(t)
	if l := e.masterList("pendidikan"); len(l) != 10 || l[0].Kode != 1 || l[9].Kode != 10 {
		t.Fatalf("pendidikan: %+v", l)
	}
	if l := e.masterList("agama"); len(l) != 7 {
		t.Fatalf("agama: %+v", l)
	}
}

func TestMasterDataTambahUbahDanPakai(t *testing.T) {
	sa := newSuper(t)
	var r struct {
		Kode int `json:"kode"`
	}
	sa.ok("POST", "/master/asuransi", map[string]any{"nama_id": "  Jamkesda  Khusus ", "nama_en": ""}, 201).JSON(&r)
	if r.Kode != 6 {
		t.Fatalf("kode berikutnya harus 6, dapat %d", r.Kode)
	}
	sa.ok("POST", "/master/asuransi", map[string]any{"nama_id": "jamkesda khusus"}, 409) // duplikat
	sa.ok("POST", "/master/tidak_ada", map[string]any{"nama_id": "x"}, 404)

	// desa memakai kode baru
	e := newEnv(t)
	id := e.orang("Pakai Asuransi", "L", "1980-01-01", map[string]any{"asuransi": r.Kode})
	var kode int
	if err := shared.admin.QueryRow(e.ctx(), "SELECT asuransi FROM penduduk_detail WHERE penduduk_id=$1", id).Scan(&kode); err != nil || kode != r.Kode {
		t.Fatalf("asuransi tersimpan %d (%v)", kode, err)
	}
	// kode yang tidak ada ditolak
	in := map[string]any{"nik": nikBaru(mustTgl("1981-01-01"), "L"), "nama": "Kode Ngawur", "jenis_kelamin": "L", "tanggal_lahir": "1981-01-01", "status_tinggal": "tetap", "wilayah_id": e.RT, "asuransi": 99}
	e.ok("POST", "/penduduk", in, 422)

	// nonaktifkan: tidak lagi aktif, tetapi data lama tetap bisa disimpan ulang
	sa.ok("PUT", fmt.Sprintf("/master/asuransi/%d", r.Kode), map[string]any{"nama_id": "Jamkesda Khusus", "nama_en": "Special Jamkesda", "aktif": false}, 204)
	var ada bool
	for _, it := range e.masterList("asuransi") {
		if it.Kode == r.Kode && !it.Aktif && it.NamaEN == "Special Jamkesda" {
			ada = true
		}
	}
	if !ada {
		t.Fatal("pilihan nonaktif harus tetap terbaca dengan nama baru")
	}
	var refs map[string][]int
	e.ok("GET", "/referensi", nil, 200).JSON(&refs)
	for _, c := range refs["asuransi"] {
		if c == r.Kode {
			t.Fatal("kode nonaktif tidak boleh muncul di /referensi")
		}
	}
	in["nik"], in["nama"], in["asuransi"] = nikBaru(mustTgl("1982-01-01"), "L"), "Data Lama", r.Kode
	e.ok("POST", "/penduduk", in, 201)
}

func TestMasterDataHanyaAdministratorPlatform(t *testing.T) {
	e := newEnv(t) // Administrator desa
	e.ok("POST", "/master/cacat", map[string]any{"nama_id": "Baru"}, 403)
	e.ok("PUT", "/master/cacat/1", map[string]any{"nama_id": "X", "aktif": true}, 403)
	e.ok("POST", "/master/permohonan/1/selesai", nil, 403)
}

func TestMasterPermohonanDesaKeAdministrator(t *testing.T) {
	e := newEnv(t)
	var a struct {
		ID int64 `json:"id"`
	}
	e.ok("POST", "/master/permohonan", map[string]any{"kelompok": "cacat", "nama": "Disleksia", "catatan": "banyak di desa kami"}, 201).JSON(&a)
	e.ok("POST", "/master/permohonan", map[string]any{"kelompok": "pekerjaan", "nama": "X Y"}, 422) // pekerjaan lewat jalur sendiri
	b := e.ok("POST", "/master/permohonan", map[string]any{"kelompok": "cacat", "nama": "Tidak perlu"}, 201).ID()

	type row struct {
		ID     int64  `json:"id"`
		Nama   string `json:"nama"`
		Status string `json:"status"`
		Kode   int    `json:"kode"`
	}
	var own []row
	e.ok("GET", "/master/permohonan", nil, 200).JSON(&own)
	if len(own) != 2 {
		t.Fatalf("desa harus melihat 2 permohonan miliknya: %+v", own)
	}
	other := newEnv(t)
	var none []row
	other.ok("GET", "/master/permohonan", nil, 200).JSON(&none)
	if len(none) != 0 {
		t.Fatalf("desa lain tidak boleh melihat: %+v", none)
	}

	sa := newSuper(t)
	var sel struct {
		Kode int `json:"kode"`
	}
	sa.ok("POST", fmt.Sprintf("/master/permohonan/%d/selesai", a.ID), map[string]any{"nama_id": "Disleksia", "nama_en": "Dyslexia"}, 200).JSON(&sel)
	if sel.Kode != 8 {
		t.Fatalf("kode hasil permohonan: %d", sel.Kode)
	}
	sa.ok("POST", fmt.Sprintf("/master/permohonan/%d/selesai", a.ID), nil, 409)
	sa.ok("POST", fmt.Sprintf("/master/permohonan/%d/tolak", b), map[string]any{"alasan": "sudah ada"}, 204)

	var done []row
	e.ok("GET", "/master/permohonan?status=selesai", nil, 200).JSON(&done)
	if len(done) != 1 || done[0].Kode != 8 {
		t.Fatalf("selesai: %+v", done)
	}
	found := false
	for _, it := range e.masterList("cacat") {
		found = found || (it.Kode == 8 && it.NamaEN == "Dyslexia")
	}
	if !found {
		t.Fatal("pilihan hasil permohonan harus muncul di master data")
	}
}
