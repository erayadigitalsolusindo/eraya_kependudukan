package tenant

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

func kunci(t *testing.T, iso string) {
	t.Helper()
	ts, err := time.Parse(time.RFC3339, iso)
	if err != nil {
		t.Fatal(err)
	}
	Clock = func() time.Time { return ts }
	t.Cleanup(func() { Clock = time.Now })
}

func TestTodayMengikutiZonaDesa(t *testing.T) {
	// instan (UTC) -> tanggal hari ini di WIB / WITA / WIT
	kasus := []struct {
		utc            string
		wib, wita, wit string
	}{
		{"2026-10-16T15:30:00Z", "2026-10-16", "2026-10-16", "2026-10-17"}, // 22:30 / 23:30 / 00:30
		{"2026-10-16T16:59:59Z", "2026-10-16", "2026-10-17", "2026-10-17"}, // 23:59 WIB, 00:59 WITA
		{"2026-10-16T17:00:00Z", "2026-10-17", "2026-10-17", "2026-10-17"}, // tepat 00:00 WIB
		{"2026-10-16T20:30:00Z", "2026-10-17", "2026-10-17", "2026-10-17"}, // dini hari WIB: UTC masih tanggal 16
		{"2026-10-16T00:00:00Z", "2026-10-16", "2026-10-16", "2026-10-16"},
		{"2026-12-31T20:30:00Z", "2027-01-01", "2027-01-01", "2027-01-01"}, // pergantian tahun
		{"2026-12-31T15:30:00Z", "2026-12-31", "2026-12-31", "2027-01-01"},
	}
	for _, c := range kasus {
		kunci(t, c.utc)
		for zona, want := range map[string]string{WIB: c.wib, WITA: c.wita, WIT: c.wit} {
			if got := Today(WithZone(context.Background(), zona)); got != want {
				t.Errorf("%s di %s: Today = %s, harapan %s", c.utc, zona, got, want)
			}
		}
	}
}

func TestNowMembawaZonaDanOffset(t *testing.T) {
	kunci(t, "2026-10-16T20:30:00Z")
	n := Now(WithZone(context.Background(), WIT))
	if _, off := n.Zone(); off != 9*3600 {
		t.Errorf("offset WIT = %d", off)
	}
	if n.Hour() != 5 || n.Day() != 17 {
		t.Errorf("Now WIT = %v", n)
	}
	if !n.Equal(Clock()) {
		t.Error("zona tidak boleh mengubah instan")
	}
}

func TestTanpaZonaMemakaiWIB(t *testing.T) {
	kunci(t, "2026-10-16T20:30:00Z")
	if got := Today(context.Background()); got != "2026-10-17" {
		t.Errorf("tanpa zona di context: %s (harus WIB, bukan UTC)", got)
	}
	// nama zona tak dikenal -> jatuh ke WIB, bukan panik/UTC
	if got := Today(WithZone(context.Background(), "Mars/Olympus")); got != "2026-10-17" {
		t.Errorf("zona tak dikenal: %s", got)
	}
}

func TestValidZone(t *testing.T) {
	for _, z := range Zones {
		if !ValidZone(z) {
			t.Errorf("%s harus valid", z)
		}
	}
	for _, z := range []string{"", "UTC", "asia/jakarta", "Asia/Tokyo", "WIB", "Asia/Jakarta; DROP TABLE desa"} {
		if ValidZone(z) {
			t.Errorf("%q tidak boleh valid", z)
		}
	}
	if len(Zones) != 3 {
		t.Errorf("zona = %v", Zones)
	}
}

// Penjaga regresi: tanggal "hari ini" di kode modul harus lewat tenant.Today/Now, bukan time.Now() mentah
// yang diformat jadi tanggal atau current_date UTC pada SQL (penyebab peristiwa dini hari WIB tercatat sehari lebih awal).
// current_date yang tersisa hanya boleh pada ekspresi umur (age(...)/interval), yang mengikuti TimeZone sesi desa.
func TestTidakAdaTanggalHariIniMentahDiModul(t *testing.T) {
	root := filepath.Join("..", "module")
	if _, err := os.Stat(root); err != nil {
		t.Skip("direktori modul tidak ditemukan")
	}
	mentah := regexp.MustCompile(`time\.Now\(\)\.Format\(\s*"2006-01-02"|time\.Now\(\)\.(Year|Month|Day)\(\)`)
	var temuan []string
	filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") {
			return nil
		}
		b, _ := os.ReadFile(p)
		for i, ln := range strings.Split(string(b), "\n") {
			trim := strings.TrimSpace(ln)
			if strings.HasPrefix(trim, "//") {
				continue
			}
			if mentah.MatchString(ln) {
				temuan = append(temuan, p+":"+itoa(i+1)+": "+trim)
			}
			if strings.Contains(strings.ToLower(ln), "current_date") && !strings.Contains(ln, "age(") && !strings.Contains(ln, "interval") {
				temuan = append(temuan, p+":"+itoa(i+1)+": "+trim)
			}
		}
		return nil
	})
	for _, f := range temuan {
		t.Errorf("tanggal hari ini mentah (pakai tenant.Today/tenant.Now): %s", f)
	}
}

func itoa(n int) string {
	s := ""
	for n > 0 {
		s = string(rune('0'+n%10)) + s
		n /= 10
	}
	if s == "" {
		return "0"
	}
	return s
}
