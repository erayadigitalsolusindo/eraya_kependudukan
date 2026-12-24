package surat

import (
	"encoding/json"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"github.com/erakependudukan/backend/internal/app"
	"github.com/erakependudukan/backend/internal/httpx"
)

var (
	reKodeTpl   = regexp.MustCompile(`^[A-Za-z0-9._-]{1,20}$`)
	reKodeIsian = regexp.MustCompile(`^[a-z][a-z0-9_]{1,30}$`)
)

type tplIn struct {
	Kode          string     `json:"kode"`
	Nama          string     `json:"nama"`
	Bahasa        string     `json:"bahasa"`
	HTML          string     `json:"html"`
	Isian         []isianDef `json:"isian"`
	Orientasi     string     `json:"orientasi"`
	Ukuran        string     `json:"ukuran"`
	MarginAtas    int        `json:"margin_atas"`
	MarginKanan   int        `json:"margin_kanan"`
	MarginBawah   int        `json:"margin_bawah"`
	MarginKiri    int        `json:"margin_kiri"`
	FormatNomor   string     `json:"format_nomor"`
	NomorPerJenis bool       `json:"nomor_per_jenis"`
	Aktif         *bool      `json:"aktif"`
}

// validate memeriksa & membersihkan input template; mengembalikan kode galat ("" = valid).
func (in *tplIn) validate() string {
	in.Kode, in.Nama = strings.TrimSpace(in.Kode), strings.TrimSpace(in.Nama)
	if !reKodeTpl.MatchString(in.Kode) || in.Nama == "" || len(in.Nama) > 100 || len(in.HTML) == 0 || len(in.HTML) > 200_000 {
		return "template_input_invalid"
	}
	if in.Bahasa != "id" && in.Bahasa != "en" {
		return "template_input_invalid"
	}
	if _, ok := pageSize[in.Ukuran]; !ok || (in.Orientasi != "portrait" && in.Orientasi != "landscape") {
		return "template_input_invalid"
	}
	for _, m := range []int{in.MarginAtas, in.MarginKanan, in.MarginBawah, in.MarginKiri} {
		if m < 0 || m > 60 {
			return "template_input_invalid"
		}
	}
	if !validFormatNomor(in.FormatNomor) {
		return "template_format_invalid"
	}
	if len(in.Isian) > 20 {
		return "template_input_invalid"
	}
	seen := map[string]bool{}
	for i, d := range in.Isian {
		d.Kode, d.Label = strings.TrimSpace(d.Kode), strings.TrimSpace(d.Label)
		if !reKodeIsian.MatchString(d.Kode) || reservedKode[d.Kode] || seen[d.Kode] || d.Label == "" || len(d.Label) > 60 {
			return "template_input_invalid"
		}
		if d.Tipe != "text" && d.Tipe != "textarea" && d.Tipe != "date" && d.Tipe != "number" {
			return "template_input_invalid"
		}
		seen[d.Kode] = true
		in.Isian[i] = d
	}
	in.HTML = sanitize(in.HTML)
	return ""
}

func (h *Handler) tplJSON(t *tplRow, full bool) map[string]any {
	m := map[string]any{"id": t.ID, "bawaan": t.Bawaan, "kode": t.Kode, "nama": t.Nama, "bahasa": t.Bahasa, "aktif": t.Aktif,
		"ukuran": t.Ukuran, "orientasi": t.Orientasi, "jumlah_isian": len(t.Isian), "diubah": t.BawaanID != nil}
	if full {
		m["html"], m["isian"] = t.HTML, t.Isian
		m["margin_atas"], m["margin_kanan"], m["margin_bawah"], m["margin_kiri"] = t.Atas, t.Kanan, t.Bawah, t.Kiri
		m["format_nomor"], m["nomor_per_jenis"] = t.FormatNomor, t.NomorPerJenis
	}
	return m
}

// ListTemplate: bawaan sistem + milik desa. `aktif=1` hanya yang aktif (untuk pilihan saat membuat surat).
func (h *Handler) ListTemplate(w http.ResponseWriter, r *http.Request) {
	// bawaan yang sudah punya versi desa disembunyikan: versi desa tampil sebagai gantinya
	q := "SELECT " + tplCols + " FROM surat_template t WHERE NOT EXISTS (SELECT 1 FROM surat_template o WHERE o.bawaan_id = t.id)"
	if r.URL.Query().Get("aktif") == "1" {
		q += " AND aktif"
	}
	rows, err := h.DB.Query(r.Context(), q+" ORDER BY (desa_id IS NULL), nama")
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		t, err := scanTpl(rows)
		if err != nil {
			httpx.Err(w, r, 500, "internal_error")
			return
		}
		out = append(out, h.tplJSON(t, r.URL.Query().Get("aktif") == "1")) // untuk pemilihan: sertakan isian
	}
	httpx.JSON(w, 200, out)
}

func (h *Handler) GetTemplate(w http.ResponseWriter, r *http.Request) {
	id, ok := app.IDParam(r, "id")
	if !ok {
		httpx.Err(w, r, 400, "invalid_id")
		return
	}
	t, err := loadTemplate(r.Context(), h.DB, id)
	if err != nil {
		httpx.Err(w, r, 404, "template_not_found")
		return
	}
	httpx.JSON(w, 200, h.tplJSON(t, true))
}

func isianJSON(d []isianDef) []byte {
	if d == nil {
		d = []isianDef{}
	}
	b, _ := json.Marshal(d)
	return b
}

func (h *Handler) CreateTemplate(w http.ResponseWriter, r *http.Request) {
	var in tplIn
	if httpx.Decode(r, &in) != nil {
		httpx.Err(w, r, 400, "bad_request")
		return
	}
	if code := in.validate(); code != "" {
		httpx.Err(w, r, 422, code)
		return
	}
	var id int64
	err := h.DB.QueryRow(r.Context(), `INSERT INTO surat_template(kode,nama,bahasa,html,isian,orientasi,ukuran,margin_atas,margin_kanan,margin_bawah,margin_kiri,format_nomor,nomor_per_jenis)
		VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13) RETURNING id`, in.Kode, in.Nama, in.Bahasa, in.HTML, isianJSON(in.Isian), in.Orientasi, in.Ukuran,
		in.MarginAtas, in.MarginKanan, in.MarginBawah, in.MarginKiri, in.FormatNomor, in.NomorPerJenis).Scan(&id)
	if app.UniqueName(err) != "" {
		httpx.Err(w, r, 409, "template_code_taken")
		return
	}
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	httpx.JSON(w, 201, map[string]any{"id": id})
}

// UpdateTemplate mengubah template milik desa. Template bawaan tidak diubah di tempat: perubahan disimpan sebagai
// "versi desa" (dibuat bila belum ada) yang menggantikan bawaan di desa ini; kodenya tetap sama dengan bawaan.
// Respons memuat id baris yang disimpan (pada template bawaan = id versi desa).
func (h *Handler) UpdateTemplate(w http.ResponseWriter, r *http.Request) {
	id, ok := app.IDParam(r, "id")
	var in tplIn
	if !ok || httpx.Decode(r, &in) != nil {
		httpx.Err(w, r, 400, "bad_request")
		return
	}
	if code := in.validate(); code != "" {
		httpx.Err(w, r, 422, code)
		return
	}
	ctx := r.Context()
	tx, err := h.DB.Begin(ctx)
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	defer tx.Rollback(ctx)
	cur, err := loadTemplate(ctx, tx, id)
	if err != nil {
		httpx.Err(w, r, 404, "template_not_found")
		return
	}
	saveID := cur.ID
	aktif := cur.Aktif
	if in.Aktif != nil {
		aktif = *in.Aktif
	}
	if cur.Bawaan { // bawaan: cari/buat versi desa
		in.Kode = cur.Kode
		saveID = 0
		tx.QueryRow(ctx, "SELECT id FROM surat_template WHERE bawaan_id=$1", cur.ID).Scan(&saveID)
		if saveID == 0 {
			err = tx.QueryRow(ctx, `INSERT INTO surat_template(kode,nama,bahasa,html,isian,orientasi,ukuran,margin_atas,margin_kanan,margin_bawah,margin_kiri,format_nomor,nomor_per_jenis,aktif,bawaan_id)
				VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15) RETURNING id`, in.Kode, in.Nama, in.Bahasa, in.HTML, isianJSON(in.Isian), in.Orientasi, in.Ukuran,
				in.MarginAtas, in.MarginKanan, in.MarginBawah, in.MarginKiri, in.FormatNomor, in.NomorPerJenis, aktif, cur.ID).Scan(&saveID)
			if err != nil {
				httpx.Err(w, r, 500, "internal_error")
				return
			}
			// konsep yang memakai bawaan ikut memakai versi desa
			if _, err = tx.Exec(ctx, "UPDATE surat_arsip SET template_id=$1 WHERE template_id=$2 AND status='konsep'", saveID, cur.ID); err != nil {
				httpx.Err(w, r, 500, "internal_error")
				return
			}
			if err = tx.Commit(ctx); err != nil {
				httpx.Err(w, r, 500, "internal_error")
				return
			}
			httpx.JSON(w, 200, map[string]any{"id": saveID})
			return
		}
	} else if cur.BawaanID != nil {
		in.Kode = cur.Kode // kode versi desa mengikuti bawaannya
	}
	_, err = tx.Exec(ctx, `UPDATE surat_template SET kode=$1,nama=$2,bahasa=$3,html=$4,isian=$5,orientasi=$6,ukuran=$7,margin_atas=$8,margin_kanan=$9,
		margin_bawah=$10,margin_kiri=$11,format_nomor=$12,nomor_per_jenis=$13,aktif=$14,updated_at=now() WHERE id=$15`,
		in.Kode, in.Nama, in.Bahasa, in.HTML, isianJSON(in.Isian), in.Orientasi, in.Ukuran, in.MarginAtas, in.MarginKanan, in.MarginBawah, in.MarginKiri,
		in.FormatNomor, in.NomorPerJenis, aktif, saveID)
	if app.UniqueName(err) != "" {
		httpx.Err(w, r, 409, "template_code_taken")
		return
	}
	if err != nil || tx.Commit(ctx) != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	httpx.JSON(w, 200, map[string]any{"id": saveID})
}

// ResetTemplate mengembalikan template bawaan ke aslinya dengan menghapus versi desa (revoke).
// Surat (konsep maupun arsip) yang menunjuk versi desa dialihkan kembali ke template bawaan; surat terbit tidak berubah (snapshot).
func (h *Handler) ResetTemplate(w http.ResponseWriter, r *http.Request) {
	id, ok := app.IDParam(r, "id")
	if !ok {
		httpx.Err(w, r, 400, "invalid_id")
		return
	}
	ctx := r.Context()
	tx, err := h.DB.Begin(ctx)
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	defer tx.Rollback(ctx)
	cur, err := loadTemplate(ctx, tx, id)
	if err != nil {
		httpx.Err(w, r, 404, "template_not_found")
		return
	}
	if cur.BawaanID == nil {
		httpx.Err(w, r, 409, "template_not_modified")
		return
	}
	if _, err = tx.Exec(ctx, "UPDATE surat_arsip SET template_id=$1 WHERE template_id=$2", *cur.BawaanID, cur.ID); err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	if _, err = tx.Exec(ctx, "DELETE FROM surat_template WHERE id=$1", cur.ID); err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	if err = tx.Commit(ctx); err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	httpx.JSON(w, 200, map[string]any{"id": *cur.BawaanID})
}

// CopyTemplate menyalin template (mis. bawaan) menjadi milik desa agar dapat diubah.
func (h *Handler) CopyTemplate(w http.ResponseWriter, r *http.Request) {
	id, ok := app.IDParam(r, "id")
	if !ok {
		httpx.Err(w, r, 400, "invalid_id")
		return
	}
	t, err := loadTemplate(r.Context(), h.DB, id)
	if err != nil {
		httpx.Err(w, r, 404, "template_not_found")
		return
	}
	for i := 0; i < 20; i++ { // cari kode kosong: KODE, KODE-2, KODE-3, ...
		kode := t.Kode
		if i > 0 {
			kode = truncKode(t.Kode, 17) + "-" + strconv.Itoa(i+1)
		}
		var nid int64
		err = h.DB.QueryRow(r.Context(), `INSERT INTO surat_template(kode,nama,bahasa,html,isian,orientasi,ukuran,margin_atas,margin_kanan,margin_bawah,margin_kiri,format_nomor,nomor_per_jenis)
			VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13) RETURNING id`, kode, t.Nama, t.Bahasa, t.HTML, isianJSON(t.Isian), t.Orientasi, t.Ukuran,
			t.Atas, t.Kanan, t.Bawah, t.Kiri, t.FormatNomor, t.NomorPerJenis).Scan(&nid)
		if app.UniqueName(err) != "" {
			continue
		}
		if err != nil {
			httpx.Err(w, r, 500, "internal_error")
			return
		}
		httpx.JSON(w, 201, map[string]any{"id": nid})
		return
	}
	httpx.Err(w, r, 409, "template_code_taken")
}

func (h *Handler) DeleteTemplate(w http.ResponseWriter, r *http.Request) {
	id, ok := app.IDParam(r, "id")
	if !ok {
		httpx.Err(w, r, 400, "invalid_id")
		return
	}
	cur, err := loadTemplate(r.Context(), h.DB, id)
	if err != nil {
		httpx.Err(w, r, 404, "template_not_found")
		return
	}
	if cur.Bawaan || cur.BawaanID != nil { // bawaan & versi desanya tidak dihapus; versi desa dikembalikan lewat ResetTemplate
		httpx.Err(w, r, 403, "template_builtin_readonly")
		return
	}
	var used bool
	h.DB.QueryRow(r.Context(), "SELECT EXISTS(SELECT 1 FROM surat_arsip WHERE template_id=$1)", id).Scan(&used)
	if used {
		httpx.Err(w, r, 409, "template_in_use")
		return
	}
	if _, err := h.DB.Exec(r.Context(), "DELETE FROM surat_template WHERE id=$1", id); err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// Kode mengembalikan daftar kode isian bawaan (dokumentasi untuk editor template).
func (h *Handler) Kode(w http.ResponseWriter, r *http.Request) { httpx.JSON(w, 200, kodeGroups) }

func truncKode(s string, n int) string {
	if len(s) > n {
		return s[:n]
	}
	return s
}
