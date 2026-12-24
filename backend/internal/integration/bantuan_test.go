package integration

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
)

// rawPost mengirim badan mentah (mis. gambar) sebagai pengguna env ini.
func (e *Env) rawPost(path string, body []byte, want int) {
	e.t.Helper()
	req := httptest.NewRequest("POST", "/api/v1"+path, bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+e.token)
	w := httptest.NewRecorder()
	shared.router.ServeHTTP(w, req)
	if w.Code != want {
		e.t.Fatalf("POST %s: kode %d, harapan %d\n%s", path, w.Code, want, w.Body.String())
	}
	_ = http.StatusOK
}

func TestBantuanAlurDanJejak(t *testing.T) {
	e := newEnv(t)
	var u struct {
		ID int64 `json:"id"`
	}
	prog := map[string]any{"nama": "BLT Desa", "sumber": "desa", "jenis": "uang", "sasaran": "penduduk", "nilai": 300000, "kuota": 1, "mulai": "2020-01-01"}
	e.ok("POST", "/bantuan", map[string]any{"nama": "", "sumber": "desa", "jenis": "uang", "sasaran": "penduduk", "nilai": 1, "mulai": "2020-01-01"}, 422)
	e.ok("POST", "/bantuan", map[string]any{"nama": "X", "sumber": "desa", "jenis": "uang", "sasaran": "penduduk", "nilai": 0, "mulai": "2020-01-01"}, 422) // uang wajib bernilai
	e.ok("POST", "/bantuan", prog, 201).JSON(&u)
	pr := u.ID
	e.ok("POST", "/bantuan", prog, 409) // nama kembar

	a := e.orang("Ani Penerima", "P", "1980-01-01", nil)
	b := e.orang("Budi Lain", "L", "1981-01-01", nil)
	path := "/bantuan/" + itoa64(pr) + "/penerima"
	e.ok("POST", path, map[string]any{"keluarga_id": 5}, 422) // sasaran penduduk
	e.ok("POST", path, map[string]any{"penduduk_id": a}, 201).JSON(&u)
	pid := u.ID
	e.ok("POST", path, map[string]any{"penduduk_id": a}, 409) // ganda
	e.ok("POST", path, map[string]any{"penduduk_id": b}, 409) // kuota 1 penuh

	sal := "/bantuan/penerima/" + itoa64(pid) + "/salurkan"
	e.ok("POST", sal, map[string]any{"tanggal": "2019-01-01"}, 422) // sebelum program mulai
	e.ok("POST", sal, map[string]any{"tanggal": "2020-02-01", "jumlah": 300000}, 204)
	e.ok("POST", sal, map[string]any{"tanggal": "2020-02-01"}, 409) // sudah diterima

	var p struct {
		Diterima int   `json:"diterima"`
		Tersalur int64 `json:"tersalur"`
	}
	e.ok("GET", "/bantuan/"+itoa64(pr), nil, 200).JSON(&p)
	if p.Diterima != 1 || p.Tersalur != 300000 {
		t.Fatalf("ringkasan salah: %+v", p)
	}

	// foto bukti: lebih dari satu, maks. 6, dan tercatat di audit
	png := []byte("\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR\x00\x00\x00\x01\x00\x00\x00\x01\x08\x06\x00\x00\x00\x1f\x15\xc4\x89")
	fp := "/bantuan/penerima/" + itoa64(pid) + "/foto"
	for i := 0; i < 6; i++ {
		e.rawPost(fp, png, 201)
	}
	e.rawPost(fp, png, 422) // melewati batas
	var fl struct {
		Data []struct {
			ID int64 `json:"id"`
		} `json:"data"`
	}
	e.ok("GET", fp, nil, 200).JSON(&fl)
	if len(fl.Data) != 6 {
		t.Fatalf("foto: %d", len(fl.Data))
	}
	e.ok("GET", fp+"/"+itoa64(fl.Data[0].ID), nil, 200)
	e.ok("DELETE", fp+"/"+itoa64(fl.Data[0].ID), nil, 204)

	bat := "/bantuan/penerima/" + itoa64(pid) + "/batal"
	e.ok("POST", bat, map[string]any{"alasan": ""}, 422)
	e.ok("POST", bat, map[string]any{"alasan": "salah input"}, 204)
	e.ok("POST", bat, map[string]any{"alasan": "salah input"}, 409)
	e.ok("GET", "/bantuan/"+itoa64(pr), nil, 200).JSON(&p)
	if p.Diterima != 0 || p.Tersalur != 0 {
		t.Fatalf("setelah batal: %+v", p)
	}
	e.ok("POST", path, map[string]any{"penduduk_id": b}, 201) // slot kuota kembali bebas

	aksi := []string{}
	for _, r := range e.auditRows("bantuan_penerima", pid) {
		aksi = append(aksi, r.Aksi)
	}
	if len(aksi) != 10 || aksi[0] != "create" || aksi[1] != "salurkan" || aksi[2] != "foto_tambah" || aksi[8] != "foto_hapus" || aksi[9] != "batal_bantuan" {
		t.Fatalf("jejak audit: %v", aksi)
	}
}

func TestLaporanBantuan(t *testing.T) {
	e := newEnv(t)
	a := e.orang("Ani Kepala", "P", "1980-01-01", nil)
	b := e.orang("Budi Anggota", "L", "2005-01-01", nil)
	e.orang("Candra Tanpa KK", "L", "1990-01-01", nil)
	kk := e.kk(a)
	e.anggota(kk, b, 4)

	var u struct {
		ID int64 `json:"id"`
	}
	e.ok("POST", "/bantuan", map[string]any{"nama": "BLT", "sumber": "desa", "jenis": "uang", "sasaran": "penduduk", "nilai": 300000, "kuota": 4, "mulai": "2020-01-01"}, 201).JSON(&u)
	blt := u.ID
	e.ok("POST", "/bantuan", map[string]any{"nama": "Sembako", "sumber": "pusat", "jenis": "barang", "sasaran": "keluarga", "nilai": 0, "mulai": "2020-01-01"}, 201).JSON(&u)
	sembako := u.ID

	// BLT: Ani diterima (Maret 2024, 300 rb); Budi didaftarkan lalu dibatalkan. Sembako: KK diterima (Mei 2024).
	e.ok("POST", "/bantuan/"+itoa64(blt)+"/penerima", map[string]any{"penduduk_id": a}, 201).JSON(&u)
	e.ok("POST", "/bantuan/penerima/"+itoa64(u.ID)+"/salurkan", map[string]any{"tanggal": "2024-03-05", "jumlah": 300000}, 204)
	e.ok("POST", "/bantuan/"+itoa64(blt)+"/penerima", map[string]any{"penduduk_id": b}, 201).JSON(&u)
	e.ok("POST", "/bantuan/penerima/"+itoa64(u.ID)+"/batal", map[string]any{"alasan": "salah input"}, 204)
	e.ok("POST", "/bantuan/"+itoa64(sembako)+"/penerima", map[string]any{"keluarga_id": kk}, 201).JSON(&u)
	e.ok("POST", "/bantuan/penerima/"+itoa64(u.ID)+"/salurkan", map[string]any{"tanggal": "2024-05-10"}, 204)

	var lap struct {
		Ringkasan map[string]int64 `json:"ringkasan"`
		Program   []struct {
			ID       int64 `json:"id"`
			Penerima int64 `json:"penerima"`
			Diterima int64 `json:"diterima"`
			Batal    int64 `json:"batal"`
			Tersalur int64 `json:"tersalur"`
		} `json:"program"`
		Bulan []struct {
			Diterima int64 `json:"diterima"`
			Tersalur int64 `json:"tersalur"`
		} `json:"bulan"`
		Wilayah []struct {
			ID       int   `json:"id"`
			Penerima int64 `json:"penerima"`
			Diterima int64 `json:"diterima"`
			Tersalur int64 `json:"tersalur"`
		} `json:"wilayah"`
		Sebaran []int64 `json:"sebaran"`
	}
	e.ok("GET", "/laporan/bantuan?tahun=1999", nil, 422)
	e.ok("GET", "/laporan/bantuan?tahun=2024&fresh=1", nil, 200).JSON(&lap)
	r := lap.Ringkasan
	if r["program"] != 2 || r["penerima"] != 2 || r["diterima"] != 2 || r["batal"] != 1 || r["tersalur"] != 300000 {
		t.Fatalf("ringkasan: %v", r)
	}
	if len(lap.Program) != 2 {
		t.Fatalf("program: %+v", lap.Program)
	}
	for _, p := range lap.Program {
		if p.ID == blt && (p.Penerima != 1 || p.Diterima != 1 || p.Batal != 1 || p.Tersalur != 300000) {
			t.Fatalf("BLT: %+v", p)
		}
	}
	if lap.Bulan[2].Diterima != 1 || lap.Bulan[2].Tersalur != 300000 || lap.Bulan[4].Diterima != 1 || lap.Bulan[0].Diterima != 0 {
		t.Fatalf("bulan: %+v", lap.Bulan)
	}
	// semua penerima berada di RT env ini; angkanya naik sampai ke dusun induk
	var rt int64
	for _, w := range lap.Wilayah {
		if w.ID == e.RT {
			rt = w.Penerima
		}
		if w.Penerima > 2 {
			t.Fatalf("wilayah %d: %+v", w.ID, w)
		}
	}
	if rt != 2 {
		t.Fatalf("RT: %d penerima, harapan 2", rt)
	}
	// Ani: BLT + Sembako(KK) = 2; Budi: Sembako lewat KK = 1; Candra: 0
	if lap.Sebaran[0] < 1 || lap.Sebaran[1] < 1 || lap.Sebaran[2] < 1 {
		t.Fatalf("sebaran: %v", lap.Sebaran)
	}

	// filter satu program membatasi bulan & wilayah
	e.ok("GET", "/laporan/bantuan?tahun=2024&program_id="+itoa64(sembako)+"&fresh=1", nil, 200).JSON(&lap)
	if lap.Bulan[2].Diterima != 0 || lap.Bulan[4].Diterima != 1 {
		t.Fatalf("bulan terfilter: %+v", lap.Bulan)
	}
}
