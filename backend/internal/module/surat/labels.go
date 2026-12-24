package surat

import (
	"fmt"

	"github.com/erakependudukan/backend/internal/domain"
)

// Label data referensi untuk isi surat (urutan = kode 1..n pada domain.Referensi).
// Surat dicetak dalam bahasa template (id/en); label UI aplikasi ada di kamus frontend (ref.<kelompok>.<kode>).
var refLabels = map[string]map[string][]string{
	"id": {
		"agama":          {"Islam", "Kristen", "Katolik", "Hindu", "Buddha", "Khonghucu", "Kepercayaan terhadap Tuhan YME"},
		"warga_negara":   {"WNI", "WNA", "Dua kewarganegaraan"},
		"status_kawin":   {"Belum kawin", "Kawin", "Cerai hidup", "Cerai mati"},
		"golongan_darah": {"A", "B", "AB", "O", "A+", "A-", "B+", "B-", "AB+", "AB-", "O+", "O-", "Tidak tahu"},
		"pendidikan": {"Tidak / belum sekolah", "Belum tamat SD/sederajat", "Tamat SD/sederajat", "SLTP/sederajat", "SLTA/sederajat", "Diploma I/II",
			"Akademi/Diploma III/Sarjana Muda", "Diploma IV/Strata I", "Strata II", "Strata III"},
		"pekerjaan": {"Belum/tidak bekerja", "Mengurus rumah tangga", "Pelajar/mahasiswa", "Pensiunan", "Pegawai negeri sipil", "TNI", "Polri",
			"Petani/pekebun", "Peternak", "Nelayan/perikanan", "Karyawan swasta", "Karyawan BUMN/BUMD", "Karyawan honorer", "Buruh harian lepas",
			"Buruh tani/perkebunan", "Pembantu rumah tangga", "Tukang (bangunan/kayu/las, dll.)", "Pedagang", "Wiraswasta", "Guru", "Dosen",
			"Dokter/tenaga kesehatan", "Bidan/perawat", "Sopir/transportasi", "Perangkat desa", "Kepala desa", "Seniman/artis", "Pengacara/notaris", "Lainnya"},
		"jenis_kelamin": {"Laki-laki", "Perempuan"},
	},
	"en": {
		"agama":          {"Islam", "Protestant", "Catholic", "Hindu", "Buddhist", "Confucian", "Belief in One Almighty God"},
		"warga_negara":   {"Indonesian citizen", "Foreign national", "Dual citizenship"},
		"status_kawin":   {"Single", "Married", "Divorced", "Widowed"},
		"golongan_darah": {"A", "B", "AB", "O", "A+", "A-", "B+", "B-", "AB+", "AB-", "O+", "O-", "Unknown"},
		"pendidikan": {"No / not yet in school", "Elementary, not completed", "Elementary school", "Junior high school", "Senior high school", "Diploma I/II",
			"Academy / Diploma III", "Diploma IV / Bachelor's", "Master's", "Doctorate"},
		"pekerjaan": {"Not working", "Homemaker", "Student", "Retiree", "Civil servant", "Military (TNI)", "Police (Polri)", "Farmer / planter",
			"Livestock breeder", "Fisher", "Private employee", "State-owned enterprise employee", "Contract / honorary employee", "Casual daily laborer",
			"Farm / plantation laborer", "Domestic worker", "Craftsman (construction / carpentry / welding)", "Trader", "Self-employed", "Teacher", "Lecturer",
			"Doctor / health worker", "Midwife / nurse", "Driver / transportation", "Village official", "Village head", "Artist / performer", "Lawyer / notary", "Other"},
		"jenis_kelamin": {"Male", "Female"},
	},
}

func refLabel(lang, group string, code int) string {
	if n, ok := domain.RefName(lang, group, code); ok { // master data (dapat diubah Administrator)
		return n
	}
	l := refLabels[lang][group]
	if code < 1 || code > len(l) {
		return ""
	}
	return l[code-1]
}

var months = map[string][]string{
	"id": {"Januari", "Februari", "Maret", "April", "Mei", "Juni", "Juli", "Agustus", "September", "Oktober", "November", "Desember"},
	"en": {"January", "February", "March", "April", "May", "June", "July", "August", "September", "October", "November", "December"},
}

var romans = []string{"I", "II", "III", "IV", "V", "VI", "VII", "VIII", "IX", "X", "XI", "XII"}

// longDate: "1 Januari 1990" / "1 January 1990".
func longDate(lang string, y, m, d int) string {
	if m < 1 || m > 12 {
		return ""
	}
	return fmt.Sprintf("%d %s %d", d, months[lang][m-1], y)
}
