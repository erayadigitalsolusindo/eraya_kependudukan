package integration

import (
	"fmt"
	"testing"

	"github.com/erakependudukan/backend/internal/module/penduduk"
)

type pohon struct {
	Orang struct {
		Nama string `json:"nama"`
		Ayah *struct {
			Nama string `json:"nama"`
			Ayah *struct {
				Nama string `json:"nama"`
			} `json:"ayah"`
		} `json:"ayah"`
		Ibu *struct {
			Nama      string `json:"nama"`
			Terdaftar bool   `json:"terdaftar"`
		} `json:"ibu"`
		Anak []struct {
			Nama string `json:"nama"`
		} `json:"anak"`
		Pasangan []struct {
			Nama string `json:"nama"`
		} `json:"pasangan"`
	} `json:"orang"`
	Saudara []struct {
		Nama string `json:"nama"`
	} `json:"saudara"`
}

func TestSilsilahDariNIK(t *testing.T) {
	e := newEnv(t)
	kakek := e.orang("Kakek", "L", "1940-01-01", nil)
	nikKakek := scalar[string](e, "SELECT nik FROM penduduk WHERE id=$1", kakek)
	ayah := e.orang("Ayah", "L", "1965-02-02", map[string]any{"nik_ayah": nikKakek, "nama_ayah": "Kakek"})
	nikAyah := scalar[string](e, "SELECT nik FROM penduduk WHERE id=$1", ayah)
	// ibu tidak terdaftar di sistem: hanya nama
	anak1 := e.orang("Anak Satu", "L", "1990-03-03", map[string]any{"nik_ayah": nikAyah, "nama_ibu": "Ibu Luar"})
	e.orang("Anak Dua", "P", "1992-04-04", map[string]any{"nik_ayah": nikAyah})

	var p pohon
	e.ok("GET", fmt.Sprintf("/silsilah/%d", anak1), nil, 200).JSON(&p)
	if p.Orang.Ayah == nil || p.Orang.Ayah.Nama != "Ayah" || p.Orang.Ayah.Ayah == nil || p.Orang.Ayah.Ayah.Nama != "Kakek" {
		t.Fatalf("leluhur salah: %+v", p.Orang)
	}
	if p.Orang.Ibu == nil || p.Orang.Ibu.Terdaftar || p.Orang.Ibu.Nama != "Ibu Luar" {
		t.Fatalf("ibu tak terdaftar harus tampil sebagai simpul: %+v", p.Orang.Ibu)
	}
	if len(p.Saudara) != 1 || p.Saudara[0].Nama != "Anak Dua" {
		t.Fatalf("saudara: %+v", p.Saudara)
	}

	// keturunan lewat blind index (nik_ayah terenkripsi, tak bisa di-JOIN langsung)
	e.ok("GET", fmt.Sprintf("/silsilah/%d", kakek), nil, 200).JSON(&p)
	if len(p.Orang.Anak) != 1 || p.Orang.Anak[0].Nama != "Ayah" {
		t.Fatalf("anak kakek: %+v", p.Orang.Anak)
	}

	// backfill: indeks kosong (data lama) diisi ulang dari NIK terenkripsi
	e.exec("UPDATE penduduk_detail SET nik_ayah_idx=NULL WHERE penduduk_id=$1", anak1)
	e.ok("GET", fmt.Sprintf("/silsilah/%d", ayah), nil, 200).JSON(&p)
	if len(p.Orang.Anak) != 1 {
		t.Fatalf("tanpa indeks hanya 1 anak terlihat: %+v", p.Orang.Anak)
	}
	if _, err := penduduk.BackfillParentIndex(e.ctx(), shared.admin); err != nil {
		t.Fatal(err)
	}
	e.ok("GET", fmt.Sprintf("/silsilah/%d", ayah), nil, 200).JSON(&p)
	if len(p.Orang.Anak) != 2 {
		t.Fatalf("setelah backfill 2 anak: %+v", p.Orang.Anak)
	}
	e.ok("GET", "/silsilah/999999999", nil, 404)

	// NIK ayah diganti -> nik_ayah anak ikut berubah dan pohon tetap tersambung
	nikBaruAyah := nikBaru(mustTgl("1965-02-02"), "L")
	e.ok("PUT", fmt.Sprintf("/penduduk/%d", ayah), map[string]any{"nik": nikBaruAyah, "nama": "Ayah", "jenis_kelamin": "L", "tanggal_lahir": "1965-02-02", "status_tinggal": "tetap", "wilayah_id": e.RT, "nik_ayah": nikKakek, "nama_ayah": "Kakek"}, 204)
	var anak struct {
		NIKAyah string `json:"nik_ayah"`
	}
	e.ok("GET", fmt.Sprintf("/penduduk/%d", anak1), nil, 200).JSON(&anak)
	if anak.NIKAyah != nikBaruAyah {
		t.Fatalf("nik_ayah anak harus mengikuti NIK baru: %q", anak.NIKAyah)
	}
	e.ok("GET", fmt.Sprintf("/silsilah/%d", anak1), nil, 200).JSON(&p)
	if p.Orang.Ayah == nil || p.Orang.Ayah.Nama != "Ayah" {
		t.Fatalf("ayah harus tetap ditemukan: %+v", p.Orang.Ayah)
	}
}
