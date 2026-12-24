package integration

import "testing"

// Mengubah template bawaan menghasilkan versi desa (bawaan tak tersentuh); "kembalikan" menghapus versi desa.
func TestTemplateBawaanDapatDiubahLaluDikembalikan(t *testing.T) {
	e := newEnv(t)
	bawaan := scalar[int64](e, "SELECT id FROM surat_template WHERE desa_id IS NULL AND aktif ORDER BY id LIMIT 1")
	kode := scalar[string](e, "SELECT kode FROM surat_template WHERE id=$1", bawaan)
	htmlAsli := scalar[string](e, "SELECT html FROM surat_template WHERE id=$1", bawaan)

	r := e.ok("GET", "/surat/template/"+itoa64(bawaan), nil, 200)
	var full map[string]any
	r.JSON(&full)
	for _, k := range []string{"id", "bawaan", "diubah", "jumlah_isian"} {
		delete(full, k)
	}
	full["nama"] = "Nama Ubahan Desa"
	full["html"] = "<p>Isi ubahan {{nama}}</p>"
	full["kode"] = "KODE-DIABAIKAN" // kode versi desa selalu mengikuti bawaan

	pid := e.orang("Pemohon", "L", "1980-01-01", nil)
	konsep := e.ok("POST", "/surat", map[string]any{"template_id": bawaan, "penduduk_id": pid}, 201).ID()

	var out struct {
		ID int64 `json:"id"`
	}
	e.ok("PUT", "/surat/template/"+itoa64(bawaan), full, 200).JSON(&out)
	if out.ID == 0 || out.ID == bawaan {
		t.Fatalf("id versi desa = %d, harus baris baru (bawaan %d)", out.ID, bawaan)
	}
	if got := scalar[string](e, "SELECT kode FROM surat_template WHERE id=$1", out.ID); got != kode {
		t.Errorf("kode versi desa = %q, harapan %q", got, kode)
	}
	if got := scalar[string](e, "SELECT html FROM surat_template WHERE id=$1", bawaan); got != htmlAsli {
		t.Error("template bawaan ikut berubah")
	}
	if got := scalar[int64](e, "SELECT template_id FROM surat_arsip WHERE id=$1", konsep); got != out.ID {
		t.Errorf("konsep harus beralih ke versi desa, template_id = %d", got)
	}

	// edit kedua memperbarui baris yang sama (tidak menggandakan)
	full["nama"] = "Nama Ubahan 2"
	e.ok("PUT", "/surat/template/"+itoa64(bawaan), full, 200).JSON(&out)
	if n := scalar[int](e, "SELECT count(*) FROM surat_template WHERE bawaan_id=$1", bawaan); n != 1 {
		t.Errorf("jumlah versi desa = %d, harapan 1", n)
	}

	// daftar: bawaan yang diubah digantikan versi desa
	var daftar []struct {
		ID     int64  `json:"id"`
		Nama   string `json:"nama"`
		Bawaan bool   `json:"bawaan"`
		Diubah bool   `json:"diubah"`
	}
	e.ok("GET", "/surat/template", nil, 200).JSON(&daftar)
	var ketemuDesa bool
	for _, x := range daftar {
		if x.ID == bawaan {
			t.Error("bawaan yang sudah diubah tidak boleh tampil di daftar")
		}
		if x.ID == out.ID {
			ketemuDesa = x.Diubah && !x.Bawaan && x.Nama == "Nama Ubahan 2"
		}
	}
	if !ketemuDesa {
		t.Error("versi desa tidak tampil di daftar sebagai bawaan yang diubah")
	}

	// versi desa tidak bisa dihapus biasa; harus dikembalikan
	e.ok("DELETE", "/surat/template/"+itoa64(out.ID), nil, 403)

	e.ok("POST", "/surat/template/"+itoa64(out.ID)+"/kembalikan", nil, 200)
	if n := scalar[int](e, "SELECT count(*) FROM surat_template WHERE bawaan_id=$1", bawaan); n != 0 {
		t.Errorf("versi desa masih ada setelah dikembalikan (%d)", n)
	}
	if got := scalar[int64](e, "SELECT template_id FROM surat_arsip WHERE id=$1", konsep); got != bawaan {
		t.Errorf("konsep harus kembali ke bawaan, template_id = %d", got)
	}
	e.ok("POST", "/surat/template/"+itoa64(bawaan)+"/kembalikan", nil, 409) // bawaan murni tidak bisa "dikembalikan"
	e.ok("GET", "/surat/template/"+itoa64(bawaan), nil, 200)
}
