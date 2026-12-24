package domain

import "sync/atomic"

// Referensi: daftar kode valid per kelompok data referensi penduduk.
// Backend hanya mengenal KODE; label per bahasa ada di frontend (kunci `ref.<kelompok>.<kode>`).
// Menambah opsi baru = tambah kode di sini + label di kamus id/en frontend.
var Referensi = map[string][]int{
	"agama":              seq(1, 7),
	"warga_negara":       seq(1, 3),
	"pendidikan":         seq(1, 10), // dipakai juga untuk pendidikan_sedang
	"pekerjaan":          seq(1, 29),
	"status_kawin":       seq(1, 4),
	"golongan_darah":     seq(1, 13),
	"cacat":              seq(1, 7),
	"sakit_menahun":      seq(1, 10),
	"cara_kb":            seq(1, 9),
	"ktp_el":             seq(1, 4),
	"asuransi":           seq(1, 5),
	"tempat_dilahirkan":  seq(1, 5),
	"jenis_kelahiran":    seq(1, 4),
	"penolong_kelahiran": seq(1, 4),
}

func seq(a, b int) []int {
	out := make([]int, 0, b-a+1)
	for i := a; i <= b; i++ {
		out = append(out, i)
	}
	return out
}

// RefItem = satu pilihan master data (tabel master_data).
type RefItem struct {
	Kode   int    `json:"kode"`
	NamaID string `json:"nama_id"`
	NamaEN string `json:"nama_en"`
	Aktif  bool   `json:"aktif"`
	Urut   int    `json:"urut"`
}

// MasterGroups = kelompok referensi yang dikelola lewat master data (selebihnya memakai daftar baku di atas).
var MasterGroups = []string{"agama", "pendidikan", "golongan_darah", "cacat", "sakit_menahun", "cara_kb", "asuransi",
	"tempat_dilahirkan", "jenis_kelahiran", "penolong_kelahiran", "ktp_el"}

func IsMasterGroup(g string) bool {
	for _, m := range MasterGroups {
		if m == g {
			return true
		}
	}
	return false
}

// refStore = salinan master_data di memori (dimuat saat start, diperbarui saat ada perubahan dan berkala).
// Belum dimuat (mis. tes unit) -> memakai daftar baku `Referensi`.
var refStore atomic.Pointer[map[string][]RefItem]

func SetRefs(m map[string][]RefItem) { refStore.Store(&m) }

// Refs mengembalikan salinan master data per kelompok (nil bila belum dimuat).
func Refs() map[string][]RefItem {
	if p := refStore.Load(); p != nil {
		return *p
	}
	return nil
}

func refItems(group string) ([]RefItem, bool) {
	if m := Refs(); m != nil {
		if l, ok := m[group]; ok {
			return l, true
		}
	}
	return nil, false
}

// RefCodes: kode yang boleh dipilih (aktif) pada kelompok, berurutan.
func RefCodes(group string) []int {
	if l, ok := refItems(group); ok {
		out := make([]int, 0, len(l))
		for _, it := range l {
			if it.Aktif {
				out = append(out, it.Kode)
			}
		}
		return out
	}
	return Referensi[group]
}

// AllRefCodes: semua kode termasuk yang sudah dinonaktifkan (untuk laporan atas data lama).
func AllRefCodes(group string) []int {
	if l, ok := refItems(group); ok {
		out := make([]int, 0, len(l))
		for _, it := range l {
			out = append(out, it.Kode)
		}
		return out
	}
	return Referensi[group]
}

// ValidRef memeriksa kode pada kelompok referensi. Kode nonaktif tetap sah (data lama boleh disimpan ulang).
func ValidRef(group string, code int) bool {
	for _, c := range AllRefCodes(group) {
		if c == code {
			return true
		}
	}
	return false
}

// RefName: nama pilihan master data menurut bahasa ("id"/"en"); ok=false bila bukan master data / kode tak dikenal.
func RefName(lang, group string, code int) (string, bool) {
	l, ok := refItems(group)
	if !ok {
		return "", false
	}
	for _, it := range l {
		if it.Kode == code {
			if lang == "en" {
				return it.NamaEN, true
			}
			return it.NamaID, true
		}
	}
	return "", false
}
