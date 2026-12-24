package surat

import (
	"testing"
	"time"
)

func TestParseTanggalDefaultMengikutiHariDesa(t *testing.T) {
	wib := time.FixedZone("WIB", 7*3600)
	// 17 Okt 03:30 WIB = 16 Okt 20:30 UTC: surat yang dibuat dini hari harus bertanggal 17, bukan 16
	hari := time.Date(2026, 10, 17, 3, 30, 0, 0, wib)
	got, ok := parseTanggal("", hari)
	if !ok || got.Format("2006-01-02") != "2026-10-17" {
		t.Errorf("default = %v,%v; harapan 2026-10-17", got, ok)
	}
	got, ok = parseTanggal("  ", hari)
	if !ok || got.Format("2006-01-02") != "2026-10-17" {
		t.Errorf("spasi = %v,%v", got, ok)
	}
}

func TestParseTanggalBatas(t *testing.T) {
	hari := time.Date(2026, 10, 17, 3, 30, 0, 0, time.FixedZone("WIB", 7*3600))
	for _, s := range []string{"2026-10-17", "2026-10-18", "2000-01-01", "2026-10-16"} {
		if _, ok := parseTanggal(s, hari); !ok {
			t.Errorf("%s harus diterima", s)
		}
	}
	for _, s := range []string{"2026-10-25", "1999-12-31", "besok", "17-10-2026"} {
		if _, ok := parseTanggal(s, hari); ok {
			t.Errorf("%s harus ditolak", s)
		}
	}
}
