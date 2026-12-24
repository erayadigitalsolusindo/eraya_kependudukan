package penduduk

import (
	"fmt"
	"math"
	"regexp"
	"strings"
	"time"

	"github.com/erakependudukan/backend/internal/domain"
)

type kind int

const (
	kText kind = iota
	kDate
	kRef
	kBool
	kInt
	kDigits16
	kEmail
	kPhone
	kEnum
	kCoord // desimal derajat; lo/hi = batas mutlak
)

// field mendeskripsikan satu kolom penduduk yang boleh diisi pengguna beserta aturan validasinya.
// Menambah isian baru = migrasi kolom + satu baris di `fields` + satu entri di konfigurasi form frontend.
type field struct {
	name      string
	kind      kind
	ref       string // kRef: kelompok referensi
	max       int    // kText: panjang maksimum
	lo, hi    int    // kInt: rentang
	req       bool
	enum      []string // kEnum
	notFuture bool     // kDate
}

var fields = []field{
	{name: "nik", kind: kDigits16, req: true},
	{name: "nama", kind: kText, max: 100, req: true},
	{name: "jenis_kelamin", kind: kEnum, enum: []string{"L", "P"}, req: true},
	{name: "tempat_lahir", kind: kText, max: 100},
	{name: "tanggal_lahir", kind: kDate, req: true, notFuture: true},
	{name: "waktu_lahir", kind: kText, max: 5},
	{name: "agama", kind: kRef, ref: "agama"},
	{name: "warga_negara", kind: kRef, ref: "warga_negara"},
	{name: "suku", kind: kText, max: 50},
	{name: "bahasa", kind: kText, max: 50},

	{name: "pendidikan", kind: kRef, ref: "pendidikan"},
	{name: "pendidikan_sedang", kind: kRef, ref: "pendidikan"},
	{name: "pekerjaan", kind: kRef, ref: "pekerjaan"},
	{name: "pekerjaan_lain", kind: kText, max: 100},
	{name: "status_kawin", kind: kRef, ref: "status_kawin"},
	{name: "golongan_darah", kind: kRef, ref: "golongan_darah"},

	{name: "nik_ayah", kind: kDigits16},
	{name: "nama_ayah", kind: kText, max: 100},
	{name: "nik_ibu", kind: kDigits16},
	{name: "nama_ibu", kind: kText, max: 100},

	{name: "telepon", kind: kPhone},
	{name: "email", kind: kEmail},
	{name: "alamat", kind: kText, max: 200},
	{name: "alamat_sebelumnya", kind: kText, max: 200},

	{name: "cacat", kind: kRef, ref: "cacat"},
	{name: "sakit_menahun", kind: kRef, ref: "sakit_menahun"},
	{name: "cara_kb", kind: kRef, ref: "cara_kb"},
	{name: "hamil", kind: kBool},

	{name: "ktp_el", kind: kRef, ref: "ktp_el"},
	{name: "akta_lahir", kind: kText, max: 50},
	{name: "akta_perkawinan", kind: kText, max: 50},
	{name: "tanggal_perkawinan", kind: kDate},
	{name: "akta_perceraian", kind: kText, max: 50},
	{name: "tanggal_perceraian", kind: kDate},
	{name: "dokumen_paspor", kind: kText, max: 50},
	{name: "tanggal_akhir_paspor", kind: kDate},
	{name: "dokumen_kitas", kind: kText, max: 50},

	{name: "asuransi", kind: kRef, ref: "asuransi"},
	{name: "no_asuransi", kind: kText, max: 50},
	{name: "bpjs_ketenagakerjaan", kind: kText, max: 50},

	{name: "tempat_dilahirkan", kind: kRef, ref: "tempat_dilahirkan"},
	{name: "jenis_kelahiran", kind: kRef, ref: "jenis_kelahiran"},
	{name: "kelahiran_anak_ke", kind: kInt, lo: 1, hi: 30},
	{name: "penolong_kelahiran", kind: kRef, ref: "penolong_kelahiran"},
	{name: "berat_lahir", kind: kInt, lo: 100, hi: 10000},
	{name: "panjang_lahir", kind: kInt, lo: 10, hi: 100},

	{name: "latitude", kind: kCoord, hi: 90},
	{name: "longitude", kind: kCoord, hi: 180},
	{name: "penghasilan", kind: kInt, lo: 0, hi: 1000000000000},
	{name: "pekerja_migran", kind: kBool},
	{name: "keterangan", kind: kText, max: 500},
	{name: "status_tinggal", kind: kEnum, enum: []string{"tetap", "sementara"}, req: true},
}

var (
	reEmail = regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`)
	rePhone = regexp.MustCompile(`^\+?[0-9 \-]{5,20}$`)
)

// coreFields = kolom pada tabel `penduduk`; sisanya disimpan di `penduduk_detail` (1:1).
var coreFields = map[string]bool{
	"nik": true, "nama": true, "jenis_kelamin": true, "tempat_lahir": true, "tanggal_lahir": true,
	"agama": true, "warga_negara": true, "pendidikan": true, "pekerjaan": true, "status_kawin": true,
	"alamat": true, "status_tinggal": true,
}

// built memuat hasil validasi yang sudah dipisah per tabel (urutan kolom = urutan nilai).
type built struct {
	coreCols, detCols []string
	coreVals, detVals []any
}

// fieldError menunjuk isian yang gagal validasi.
type fieldError struct{ Field string }

func (e fieldError) Error() string { return "invalid field: " + e.Field }

func asString(v any) string {
	switch x := v.(type) {
	case nil:
		return ""
	case string:
		return strings.TrimSpace(x)
	case float64:
		return fmt.Sprint(int64(x))
	}
	return fmt.Sprint(v)
}

func asInt(v any) (int, bool) {
	switch x := v.(type) {
	case nil:
		return 0, true
	case float64:
		if x != math.Trunc(x) {
			return 0, false
		}
		return int(x), true
	case string:
		s := strings.TrimSpace(x)
		if s == "" {
			return 0, true
		}
		var n int
		if _, err := fmt.Sscanf(s, "%d", &n); err != nil || fmt.Sprint(n) != s {
			return 0, false
		}
		return n, true
	}
	return 0, false
}

// build memvalidasi isian dan mengembalikan kolom + nilai (urutan sama). Nilai kosong menjadi NULL.
func build(in map[string]any) (b built, err error) {
	for _, f := range fields {
		raw := in[f.name]
		var val any
		bad := fieldError{f.name}
		switch f.kind {
		case kText:
			s := asString(raw)
			if f.max > 0 && len([]rune(s)) > f.max {
				return built{}, bad
			}
			if s != "" {
				val = s
			}
		case kDate:
			s := asString(raw)
			if s != "" {
				t, e := time.Parse("2006-01-02", s)
				if e != nil || (f.notFuture && t.After(time.Now().Add(24*time.Hour))) {
					return built{}, bad
				}
				val = s
			}
		case kRef:
			n, ok := asInt(raw)
			// pekerjaan >= 100 = pekerjaan tambahan desa (usulan yang disetujui); keberadaannya diperiksa di resolvePekerjaan.
			if !ok || (n != 0 && !domain.ValidRef(f.ref, n) && !(f.ref == "pekerjaan" && n >= 100 && n <= 32000)) {
				return built{}, bad
			}
			if n != 0 {
				val = n
			}
		case kCoord:
			if raw != nil && asString(raw) != "" {
				x, ok := raw.(float64)
				if !ok || math.IsNaN(x) || math.Abs(x) > float64(f.hi) {
					return built{}, bad
				}
				val = x
			}
		case kBool:
			b, _ := raw.(bool)
			val = b
		case kInt:
			n, ok := asInt(raw)
			if !ok || (n != 0 && (n < f.lo || n > f.hi)) {
				return built{}, bad
			}
			if n != 0 {
				val = n
			}
		case kDigits16:
			s := asString(raw)
			if s != "" && !domain.ReDigits16.MatchString(s) {
				return built{}, bad
			}
			if s != "" {
				val = s
			}
		case kEmail:
			s := asString(raw)
			if s != "" && (len(s) > 100 || !reEmail.MatchString(s)) {
				return built{}, bad
			}
			if s != "" {
				val = s
			}
		case kPhone:
			s := asString(raw)
			if s != "" && !rePhone.MatchString(s) {
				return built{}, bad
			}
			if s != "" {
				val = s
			}
		case kEnum:
			s := asString(raw)
			if s == "" && f.name == "status_tinggal" {
				s = "tetap"
			}
			if s != "" {
				ok := false
				for _, e := range f.enum {
					ok = ok || e == s
				}
				if !ok {
					return built{}, bad
				}
				val = s
			}
		}
		if f.req && val == nil {
			return built{}, bad
		}
		if coreFields[f.name] {
			b.coreCols, b.coreVals = append(b.coreCols, f.name), append(b.coreVals, val)
		} else {
			b.detCols, b.detVals = append(b.detCols, f.name), append(b.detVals, val)
		}
	}
	return b, nil
}
