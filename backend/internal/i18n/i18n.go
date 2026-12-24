// Package i18n menyediakan katalog pesan API per bahasa. Bahasa dipilih dari header
// Accept-Language; default Indonesia. Tambah bahasa baru = tambah satu berkas katalog
// dan daftarkan di `catalogs`.
package i18n

import (
	"net/http"
	"strings"
)

const Default = "id"

var catalogs = map[string]map[string]string{
	"id": catID,
	"en": catEN,
}

// Lang memilih bahasa yang didukung dari Accept-Language ("en-US,en;q=0.9" -> "en").
func Lang(r *http.Request) string {
	for _, part := range strings.Split(r.Header.Get("Accept-Language"), ",") {
		tag := strings.ToLower(strings.TrimSpace(strings.SplitN(part, ";", 2)[0]))
		if tag == "" {
			continue
		}
		if i := strings.IndexByte(tag, '-'); i > 0 {
			tag = tag[:i]
		}
		if _, ok := catalogs[tag]; ok {
			return tag
		}
	}
	return Default
}

// T menerjemahkan kode pesan; "{nama}" diganti dengan params["nama"].
// Kode yang belum ada di katalog jatuh ke bahasa default, lalu ke kode itu sendiri.
func T(lang, code string, params map[string]string) string {
	msg, ok := catalogs[lang][code]
	if !ok {
		if msg, ok = catalogs[Default][code]; !ok {
			return code
		}
	}
	for k, v := range params {
		msg = strings.ReplaceAll(msg, "{"+k+"}", v)
	}
	return msg
}
