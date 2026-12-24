package surat

import (
	"fmt"
	"html"
	"regexp"
	"strconv"
	"strings"

	"github.com/microcosm-cc/bluemonday"
)

var rePlaceholder = regexp.MustCompile(`\{\{\s*([a-z][a-z0-9_]*)\s*\}\}`)

// Kode bawaan yang dapat dipakai pada template. Dikelompokkan untuk dokumentasi di editor (label ada di kamus frontend).
var kodeGroups = []struct {
	Group string   `json:"group"`
	Kode  []string `json:"kode"`
}{
	{"penduduk", []string{"nama", "nik", "jenis_kelamin", "tempat_lahir", "tanggal_lahir", "tempat_tanggal_lahir", "umur", "agama", "warga_negara",
		"status_kawin", "pendidikan", "pekerjaan", "golongan_darah", "alamat", "wilayah", "dusun", "rw", "rt", "no_kk", "kepala_keluarga", "nama_ayah", "nama_ibu", "telepon"}},
	{"surat", []string{"nomor_surat", "tanggal_surat", "tahun", "bulan_romawi", "kode_surat"}},
	{"desa", []string{"kop_surat", "nama_desa", "kecamatan", "kabupaten", "provinsi", "alamat_kantor", "telepon_desa", "email_desa"}},
	{"penandatangan", []string{"nama_penandatangan", "jabatan_penandatangan", "nip_penandatangan"}},
}

var reservedKode = func() map[string]bool {
	m := map[string]bool{}
	for _, g := range kodeGroups {
		for _, k := range g.Kode {
			m[k] = true
		}
	}
	return m
}()

// rawKode: nilai yang berisi HTML tepercaya buatan sistem (tidak di-escape).
var rawKode = map[string]bool{"kop_surat": true}

// policy mensanitasi HTML template: hanya tag/atribut/gaya tata letak yang aman (tanpa script, event handler, url, iframe, form).
var policy = func() *bluemonday.Policy {
	p := bluemonday.NewPolicy()
	p.AllowElements("p", "div", "span", "br", "hr", "b", "strong", "i", "em", "u", "s", "sub", "sup", "small", "big",
		"h1", "h2", "h3", "h4", "h5", "h6", "ol", "ul", "li", "table", "thead", "tbody", "tfoot", "tr", "td", "th",
		"col", "colgroup", "caption", "center", "blockquote", "pre")
	p.AllowAttrs("align", "valign", "colspan", "rowspan", "width", "height", "border", "cellpadding", "cellspacing").Globally()
	safe := regexp.MustCompile(`^[a-zA-Z0-9 .,%#()\-/"':+]*$`)
	p.AllowStyles("text-align", "font-weight", "font-style", "font-size", "font-family", "text-decoration", "line-height", "text-indent",
		"margin", "margin-top", "margin-bottom", "margin-left", "margin-right", "padding", "padding-top", "padding-bottom", "padding-left", "padding-right",
		"width", "height", "border", "border-top", "border-bottom", "border-left", "border-right", "border-collapse", "vertical-align",
		"page-break-before", "page-break-after", "page-break-inside", "letter-spacing", "white-space", "color", "background-color").
		MatchingHandler(func(v string) bool { return safe.MatchString(v) && !strings.Contains(strings.ToLower(v), "url(") }).Globally()
	return p
}()

func sanitize(s string) string { return policy.Sanitize(s) }

// render mengganti {{kode}}; nilai di-escape kecuali kode raw. Kode yang tidak dikenal menjadi kosong.
func render(tpl string, vals map[string]string, multiline map[string]bool) string {
	return rePlaceholder.ReplaceAllStringFunc(tpl, func(m string) string {
		k := rePlaceholder.FindStringSubmatch(m)[1]
		v := vals[k]
		if rawKode[k] {
			return v
		}
		v = html.EscapeString(v)
		if multiline[k] {
			v = strings.ReplaceAll(v, "\n", "<br>")
		}
		return v
	})
}

// placeholders mengembalikan kode yang dipakai pada template.
func placeholders(tpl string) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, m := range rePlaceholder.FindAllStringSubmatch(tpl, -1) {
		if !seen[m[1]] {
			seen[m[1]] = true
			out = append(out, m[1])
		}
	}
	return out
}

type layout struct {
	Bahasa    string `json:"bahasa"`
	Ukuran    string `json:"ukuran"`
	Orientasi string `json:"orientasi"`
	Atas      int    `json:"margin_atas"`
	Kanan     int    `json:"margin_kanan"`
	Bawah     int    `json:"margin_bawah"`
	Kiri      int    `json:"margin_kiri"`
}

var pageSize = map[string][2]string{
	"A4": {"210mm", "297mm"}, "F4": {"215mm", "330mm"}, "Legal": {"215.9mm", "355.6mm"}, "Letter": {"215.9mm", "279.4mm"},
}

// wrapDoc membungkus isi menjadi dokumen cetak: @page sesuai tata letak, CSP ketat (tanpa script/jaringan).
func wrapDoc(body string, l layout) string {
	sz, ok := pageSize[l.Ukuran]
	if !ok {
		sz = pageSize["A4"]
	}
	w, h := sz[0], sz[1]
	if l.Orientasi == "landscape" {
		w, h = h, w
	}
	return fmt.Sprintf(`<!doctype html><html lang="%s"><head><meta charset="utf-8">
<meta http-equiv="Content-Security-Policy" content="default-src 'none'; style-src 'unsafe-inline'; img-src data:">
<style>
@page { size: %s %s; margin: %dmm %dmm %dmm %dmm; }
html,body { margin:0; padding:0; }
body { font-family: "Times New Roman", Times, serif; font-size: 12pt; line-height: 1.4; color:#000; }
table { border-collapse: collapse; } td, th { vertical-align: top; padding: 1px 4px; }
.kop { text-align:center; line-height:1.25; border-bottom: 3px double #000; padding-bottom: 6px; margin-bottom: 14px; }
.kop .desa { font-size: 15pt; font-weight: bold; }
.kop .instansi { font-size: 12pt; font-weight: bold; }
.kop .alamat { font-size: 10pt; }
</style></head><body>%s</body></html>`, html.EscapeString(l.Bahasa), w, h, l.Atas, l.Kanan, l.Bawah, l.Kiri, body)
}

// kopSurat membuat kepala surat standar dari identitas desa.
func kopSurat(lang string, p desaProfil) string {
	p.NamaDesa = trimPrefixFold(p.NamaDesa, "desa ")
	up := strings.ToUpper
	var l1, l2, l3 string
	if lang == "en" {
		l1, l2, l3 = up(p.Kabupaten)+" REGENCY GOVERNMENT", up(p.Kecamatan)+" DISTRICT", up(p.NamaDesa)+" VILLAGE"
	} else {
		l1, l2, l3 = "PEMERINTAH KABUPATEN "+up(p.Kabupaten), "KECAMATAN "+up(p.Kecamatan), "DESA "+up(p.NamaDesa)
	}
	var sb strings.Builder
	sb.WriteString(`<div class="kop">`)
	if strings.TrimSpace(p.Kabupaten) != "" {
		sb.WriteString(`<div class="instansi">` + html.EscapeString(l1) + `</div>`)
	}
	if strings.TrimSpace(p.Kecamatan) != "" {
		sb.WriteString(`<div class="instansi">` + html.EscapeString(l2) + `</div>`)
	}
	sb.WriteString(`<div class="desa">` + html.EscapeString(l3) + `</div>`)
	var contact []string
	for _, c := range []string{p.AlamatKantor, p.Telepon, p.Email} {
		if strings.TrimSpace(c) != "" {
			contact = append(contact, html.EscapeString(c))
		}
	}
	if len(contact) > 0 {
		sb.WriteString(`<div class="alamat">` + strings.Join(contact, " &bull; ") + `</div>`)
	}
	sb.WriteString(`</div>`)
	return sb.String()
}

type desaProfil struct {
	NamaDesa, KodeDesa, Kecamatan, Kabupaten, Provinsi, AlamatKantor, Telepon, Email string
}

// ---------------------------------------------------------------- penomoran

var reNomorToken = regexp.MustCompile(`\{([a-z_]+)(?::(\d+))?\}`)
var nomorTokens = map[string]bool{"urut": true, "kode": true, "desa": true, "bulan": true, "bulan_romawi": true, "tahun": true, "tanggal": true}

// validFormatNomor: wajib memuat {urut}, hanya token yang dikenal.
func validFormatNomor(f string) bool {
	if len(f) == 0 || len(f) > 100 || !strings.Contains(f, "{urut") {
		return false
	}
	for _, m := range reNomorToken.FindAllStringSubmatch(f, -1) {
		if !nomorTokens[m[1]] {
			return false
		}
	}
	// kurung kurawal sisa yang bukan token
	return !strings.ContainsAny(reNomorToken.ReplaceAllString(f, ""), "{}")
}

// formatNomor menyusun nomor surat dari format dan nilai.
func formatNomor(f string, urut, tahun, bulan, tanggal int, kode, desa string) string {
	return reNomorToken.ReplaceAllStringFunc(f, func(m string) string {
		sm := reNomorToken.FindStringSubmatch(m)
		pad := 0
		if sm[2] != "" {
			pad, _ = strconv.Atoi(sm[2])
		}
		switch sm[1] {
		case "urut":
			return fmt.Sprintf("%0*d", pad, urut)
		case "kode":
			return kode
		case "desa":
			return desa
		case "bulan":
			return fmt.Sprintf("%02d", bulan)
		case "bulan_romawi":
			return romans[bulan-1]
		case "tahun":
			return strconv.Itoa(tahun)
		case "tanggal":
			return fmt.Sprintf("%02d", tanggal)
		}
		return m
	})
}

// trimPrefixFold menghapus awalan (tanpa membedakan huruf besar/kecil), mis. "Desa Dua" -> "Dua".
func trimPrefixFold(s, prefix string) string {
	if len(s) > len(prefix) && strings.EqualFold(s[:len(prefix)], prefix) {
		return strings.TrimSpace(s[len(prefix):])
	}
	return s
}
