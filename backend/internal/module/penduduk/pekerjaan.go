package penduduk

import (
	"net/http"
	"strings"

	"github.com/erakependudukan/backend/internal/auth"
	"github.com/jackc/pgx/v5"
)

// kodeLainnya = kode baku pekerjaan "Lainnya"; di atas 100 = pekerjaan tambahan desa (tabel pekerjaan_kustom).
const kodeLainnya = 29

// resolvePekerjaan menyesuaikan isian pekerjaan sebelum validasi:
//   - kode >= 100 harus pekerjaan tambahan yang sudah disetujui di desa ini; keterangan dikosongkan;
//   - "Lainnya" wajib disertai keterangan. Bila keterangan cocok dengan pekerjaan yang sudah disetujui, otomatis
//     dipakai kodenya; bila belum dikenal, dikembalikan sebagai usulan baru (diajukan saat data disimpan);
//   - pekerjaan lain: keterangan dikosongkan.
//
// `in` diubah di tempat. Mengembalikan teks usulan baru (kosong bila tidak ada).
func (h *Handler) resolvePekerjaan(r *http.Request, in map[string]any) (usulan string, err error) {
	kode, ok := asInt(in["pekerjaan"])
	if !ok {
		return "", fieldError{"pekerjaan"}
	}
	switch {
	case kode >= 100:
		var n int
		if h.DB.QueryRow(r.Context(), "SELECT count(*) FROM pekerjaan_kustom WHERE status='disetujui' AND kode=$1", kode).Scan(&n) != nil || n == 0 {
			return "", fieldError{"pekerjaan"}
		}
		in["pekerjaan_lain"] = nil
	case kode == kodeLainnya:
		lain := strings.Join(strings.Fields(asString(in["pekerjaan_lain"])), " ")
		if len([]rune(lain)) < 2 || len([]rune(lain)) > 100 {
			return "", fieldError{"pekerjaan_lain"}
		}
		var disetujui int
		err := h.DB.QueryRow(r.Context(), "SELECT kode FROM pekerjaan_kustom WHERE status='disetujui' AND lower(nama)=lower($1)", lain).Scan(&disetujui)
		if err == nil {
			in["pekerjaan"], in["pekerjaan_lain"] = float64(disetujui), nil
			return "", nil
		}
		if err != pgx.ErrNoRows {
			return "", err
		}
		in["pekerjaan_lain"] = lain
		return lain, nil
	default:
		in["pekerjaan_lain"] = nil
	}
	return "", nil
}

// ajukanPekerjaan memasukkan usulan baru ke antrean persetujuan (diam bila teks itu sudah pernah diusulkan/diputuskan).
func ajukanPekerjaan(r *http.Request, tx pgx.Tx, nama string) error {
	if nama == "" {
		return nil
	}
	_, err := tx.Exec(r.Context(), "INSERT INTO pekerjaan_kustom(nama, diajukan_oleh) VALUES($1,$2) ON CONFLICT (desa_id, lower(nama)) DO NOTHING",
		nama, auth.From(r.Context()).UserID)
	return err
}
