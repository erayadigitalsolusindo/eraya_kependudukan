package httpx

import (
	"encoding/json"
	"net/http"

	"github.com/erakependudukan/backend/internal/i18n"
)

func JSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

// Err menulis {"code": ..., "error": <pesan sesuai Accept-Language>}.
// Klien bisa memakai `code` sebagai kunci terjemahan sendiri.
func Err(w http.ResponseWriter, r *http.Request, status int, code string) {
	ErrP(w, r, status, code, nil)
}

// ErrP seperti Err dengan parameter untuk placeholder "{nama}".
func ErrP(w http.ResponseWriter, r *http.Request, status int, code string, params map[string]string) {
	JSON(w, status, map[string]any{"code": code, "error": i18n.T(i18n.Lang(r), code, params), "params": params})
}

func Decode(r *http.Request, v any) error {
	r.Body = http.MaxBytesReader(nil, r.Body, 1<<20)
	return json.NewDecoder(r.Body).Decode(v)
}
