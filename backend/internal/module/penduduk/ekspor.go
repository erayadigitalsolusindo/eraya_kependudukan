package penduduk

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"github.com/erakependudukan/backend/internal/tenant"
	"net/http"
	"strconv"
	"strings"

	"github.com/erakependudukan/backend/internal/app"
	"github.com/erakependudukan/backend/internal/crypt"
	"github.com/erakependudukan/backend/internal/httpx"
	"github.com/xuri/excelize/v2"
)

// kolom teks yang bisa diawali rumus (=, +, -, @) oleh pengguna: diberi awalan ' saat ekspor agar tidak dieksekusi Excel.
var kolomTeksBebas = map[string]bool{"nama": true, "tempat_lahir": true, "nama_ayah": true, "nama_ibu": true, "alamat": true, "dusun": true, "rw": true, "rt": true}

func aman(kolom, v string) string {
	if kolomTeksBebas[kolom] && v != "" && strings.ContainsRune("=+-@\t\r", rune(v[0])) {
		return "'" + v
	}
	return v
}

// tulisTabel menulis baris ke xlsx (semua sel bertipe teks: NIK 16 digit tidak rusak di Excel) atau csv.
func tulisTabel(w http.ResponseWriter, nama, format, pemisah string, header []string, data [][]string) {
	if format == "csv" {
		var buf bytes.Buffer
		buf.Write([]byte{0xEF, 0xBB, 0xBF}) // BOM agar Excel membaca UTF-8
		cw := csv.NewWriter(&buf)
		cw.Comma = ','
		if pemisah == ";" {
			cw.Comma = ';'
		} else if pemisah == "tab" {
			cw.Comma = '\t'
		}
		cw.Write(header)
		cw.WriteAll(data)
		w.Header().Set("Content-Type", "text/csv; charset=utf-8")
		w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s.csv"`, nama))
		w.Write(buf.Bytes())
		return
	}
	f := excelize.NewFile()
	defer f.Close()
	sh := f.GetSheetName(0)
	for c, h := range header {
		cell, _ := excelize.CoordinatesToCellName(c+1, 1)
		f.SetCellStr(sh, cell, h)
	}
	for r, row := range data {
		for c, v := range row {
			cell, _ := excelize.CoordinatesToCellName(c+1, r+2)
			f.SetCellStr(sh, cell, v)
		}
	}
	if st, err := f.NewStyle(&excelize.Style{Font: &excelize.Font{Bold: true}}); err == nil {
		last, _ := excelize.CoordinatesToCellName(len(header), 1)
		f.SetCellStyle(sh, "A1", last, st)
	}
	f.SetPanes(sh, &excelize.Panes{Freeze: true, YSplit: 1, TopLeftCell: "A2", ActivePane: "bottomLeft"})
	f.SetColWidth(sh, "A", "A", 20)
	f.SetColWidth(sh, "B", "B", 28)
	var buf bytes.Buffer
	if err := f.Write(&buf); err != nil {
		httpx.JSON(w, 500, map[string]any{"code": "internal_error"})
		return
	}
	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s.xlsx"`, nama))
	w.Write(buf.Bytes())
}

func formatDari(r *http.Request) string {
	if r.URL.Query().Get("format") == "csv" {
		return "csv"
	}
	return "xlsx"
}

// ImporTemplate: berkas contoh (judul kolom + 2 baris contoh).
func (h *Handler) ImporTemplate(w http.ResponseWriter, r *http.Request) {
	contoh := [][]string{
		{"3201010101800001", "Budi Santoso", "L", "Bogor", "1980-01-01", "1", "5", "6", "2", "1", "1", "tetap", "Slamet", "Marni", "081234567890", "Jl. Mawar No. 1", "Dusun I", "01", "02", "3201011111110001", "1"},
		{"3201014202820002", "Siti Aminah", "P", "Bogor", "1982-02-02", "1", "5", "2", "2", "1", "1", "tetap", "Hasan", "Yati", "", "Jl. Mawar No. 1", "Dusun I", "01", "02", "3201011111110001", "3"},
	}
	tulisTabel(w, "template-impor-penduduk", formatDari(r), r.URL.Query().Get("pemisah"), imporCols, contoh)
}

// Ekspor: daftar penduduk desa aktif (default hanya yang hidup) dalam format yang sama dengan template impor.
// Memuat data pribadi, jadi butuh hak ubah dan setiap ekspor dicatat di audit_log.
func (h *Handler) Ekspor(w http.ResponseWriter, r *http.Request) {
	semua := r.URL.Query().Get("status") == "semua"
	rows, err := h.DB.Query(r.Context(), `SELECT p.nik, p.nama, p.jenis_kelamin::text, coalesce(p.tempat_lahir,''), p.tanggal_lahir::text,
		coalesce(p.agama,0), coalesce(p.pendidikan,0), coalesce(p.pekerjaan,0), coalesce(p.status_kawin,0),
		coalesce(d.golongan_darah,0), coalesce(p.warga_negara,0), p.status_tinggal::text, coalesce(d.nama_ayah,''), coalesce(d.nama_ibu,''),
		coalesce(d.telepon,''), coalesce(p.alamat,''),
		coalesce(dsn.nama,''), coalesce(rw.nama,''), coalesce(rt.nama,''), coalesce(k.no_kk,''), coalesce(p.hubungan_keluarga,0), p.status_dasar::text
		FROM penduduk p
		LEFT JOIN penduduk_detail d ON d.penduduk_id=p.id
		LEFT JOIN keluarga k ON k.id=p.keluarga_id
		LEFT JOIN wilayah rt ON rt.id=p.wilayah_id
		LEFT JOIN wilayah rw ON rw.id=rt.parent_id
		LEFT JOIN wilayah dsn ON dsn.id=rw.parent_id
		WHERE ($1 OR p.status_dasar='hidup')
		ORDER BY coalesce(k.no_kk,'~'), p.hubungan_keluarga NULLS LAST, p.tanggal_lahir, p.id`, semua)
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	defer rows.Close()
	var data [][]string
	for rows.Next() {
		var nik, nama, jk, tempat, tgl, status, ayah, ibu, tel, alamat, dsn, rw, rt, noKK, sd string
		var agama, pend, kerja, kawin, gol, wn, shdk int
		if err := rows.Scan(&nik, &nama, &jk, &tempat, &tgl, &agama, &pend, &kerja, &kawin, &gol, &wn, &status, &ayah, &ibu, &tel, &alamat, &dsn, &rw, &rt, &noKK, &shdk, &sd); err != nil {
			httpx.Err(w, r, 500, "internal_error")
			return
		}
		n := func(v int) string {
			if v == 0 {
				return ""
			}
			return strconv.Itoa(v)
		}
		row := []string{nik, aman("nama", nama), jk, aman("tempat_lahir", tempat), tgl, n(agama), n(pend), n(kerja), n(kawin), n(gol), n(wn), status,
			aman("nama_ayah", ayah), aman("nama_ibu", ibu), crypt.DecryptField(nik, tel), aman("alamat", alamat),
			aman("dusun", dsn), aman("rw", rw), aman("rt", rt), noKK, n(shdk)}
		if semua {
			row = append(row, sd)
		}
		data = append(data, row)
	}
	if err := rows.Err(); err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	header := imporCols
	if semua {
		header = append(append([]string{}, imporCols...), "status_dasar")
	}
	// jejak dulu: tanpa catatan audit, berkas tidak diserahkan
	if err := app.Audit(r.Context(), h.DB, "ekspor", "penduduk", "", map[string]any{"jumlah": len(data), "status": map[bool]string{true: "semua", false: "hidup"}[semua], "format": formatDari(r)}); err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	tulisTabel(w, "penduduk-"+tenant.Today(r.Context()), formatDari(r), r.URL.Query().Get("pemisah"), header, data)
}
