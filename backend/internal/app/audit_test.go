package app

import (
	"reflect"
	"testing"
)

func TestDiffHanyaKolomBerubah(t *testing.T) {
	old := map[string]any{"nama": "Budi", "nik": "1", "agama": float64(1), "alamat": nil}
	cur := map[string]any{"nama": "Budi S.", "nik": "1", "agama": float64(1), "alamat": "Jl. A"}
	lama, baru := Diff(old, cur, nil, nil)
	if !reflect.DeepEqual(lama, map[string]any{"nama": "Budi", "alamat": nil}) {
		t.Errorf("lama = %v", lama)
	}
	if !reflect.DeepEqual(baru, map[string]any{"nama": "Budi S.", "alamat": "Jl. A"}) {
		t.Errorf("baru = %v", baru)
	}
}

func TestDiffTanpaPerubahanKosong(t *testing.T) {
	m := map[string]any{"a": "x", "b": float64(2), "c": nil}
	lama, baru := Diff(m, map[string]any{"a": "x", "b": float64(2), "c": nil}, nil, nil)
	if len(lama) != 0 || len(baru) != 0 {
		t.Errorf("lama=%v baru=%v, harapan kosong", lama, baru)
	}
}

func TestDiffSkipDanMask(t *testing.T) {
	old := map[string]any{"password_hash": "h1", "updated_at": "t1", "paspor": "ENC1", "nama": "A"}
	cur := map[string]any{"password_hash": "h2", "updated_at": "t2", "paspor": "ENC2", "nama": "A"}
	lama, baru := Diff(old, cur, map[string]bool{"password_hash": true, "updated_at": true}, map[string]bool{"paspor": true})
	if _, ok := lama["password_hash"]; ok {
		t.Error("kolom skip tetap tercatat")
	}
	if _, ok := lama["updated_at"]; ok {
		t.Error("updated_at tetap tercatat")
	}
	if lama["paspor"] != "***" || baru["paspor"] != "***" {
		t.Errorf("mask: %v → %v", lama["paspor"], baru["paspor"])
	}
	if len(lama) != 1 {
		t.Errorf("lama = %v", lama)
	}
}

func TestDiffKolomMuncul(t *testing.T) {
	lama, baru := Diff(map[string]any{}, map[string]any{"x": "baru"}, nil, nil)
	if lama["x"] != nil || baru["x"] != "baru" {
		t.Errorf("lama=%v baru=%v", lama, baru)
	}
	if _, ok := lama["x"]; !ok {
		t.Error("kolom baru harus ada di lama (nilai nil)")
	}
}

func TestDiffMembedakanTipe(t *testing.T) {
	// angka 1 vs teks "1" adalah perubahan nyata
	lama, _ := Diff(map[string]any{"v": float64(1)}, map[string]any{"v": "1"}, nil, nil)
	if len(lama) != 1 {
		t.Errorf("1 vs \"1\" harus dianggap beda: %v", lama)
	}
}
