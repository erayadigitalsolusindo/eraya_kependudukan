package kualitas

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAturanKodeUnikDanValid(t *testing.T) {
	seen := map[string]bool{}
	for _, r := range Rules {
		if r.Kode == "" || r.Cond == "" {
			t.Errorf("aturan tidak lengkap: %+v", r)
		}
		if seen[r.Kode] {
			t.Errorf("kode ganda: %s", r.Kode)
		}
		seen[r.Kode] = true
		switch r.Tingkat {
		case Error, Warn, Info:
		default:
			t.Errorf("%s: tingkat %q tidak dikenal", r.Kode, r.Tingkat)
		}
		if r.Entitas != "penduduk" && r.Entitas != "keluarga" {
			t.Errorf("%s: entitas %q tidak dikenal", r.Kode, r.Entitas)
		}
		if got, ok := ruleByKode(r.Kode); !ok || got.Kode != r.Kode {
			t.Errorf("ruleByKode(%s) gagal", r.Kode)
		}
	}
	if _, ok := ruleByKode("tidak_ada"); ok {
		t.Error("kode tak dikenal harus ditolak (mencegah SQL dari input pengguna)")
	}
}

// Setiap aturan wajib punya label & penjelasan di kamus frontend (id dan en), supaya UI tidak menampilkan kunci mentah.
func TestSetiapAturanPunyaLabelDiKamus(t *testing.T) {
	for _, f := range []string{"id.ts", "en.ts"} {
		p := filepath.Join("..", "..", "..", "..", "frontend", "src", "lib", "i18n", f)
		b, err := os.ReadFile(p)
		if err != nil {
			t.Skipf("kamus frontend tidak ditemukan (%v)", err)
		}
		s := string(b)
		for _, r := range Rules {
			for _, k := range []string{"kualitas.rule." + r.Kode, "kualitas.desc." + r.Kode} {
				if !strings.Contains(s, "'"+k+"'") {
					t.Errorf("%s: kunci %s belum ada", f, k)
				}
			}
		}
	}
}
