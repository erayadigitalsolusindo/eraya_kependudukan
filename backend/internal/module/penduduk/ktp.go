package penduduk

import (
	"errors"
	"io"
	"net/http"
	"strconv"

	"github.com/erakependudukan/backend/internal/app"
	"github.com/erakependudukan/backend/internal/auth"
	"github.com/erakependudukan/backend/internal/crypt"
	"github.com/erakependudukan/backend/internal/httpx"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
)

const maxKTP = 4 << 20 // 4 MB (berkas asli, sebelum enkripsi)

// ktpAAD mengikat ciphertext ke penduduk & sisi sehingga tidak bisa ditukar antar baris.
func ktpAAD(id int64, sisi string) []byte {
	return []byte("ktp|" + strconv.FormatInt(id, 10) + "|" + sisi)
}

func sisiParam(r *http.Request) (string, bool) {
	s := chi.URLParam(r, "sisi")
	return s, s == "depan" || s == "belakang"
}

func (h *Handler) nikOf(r *http.Request, id int64) (string, bool) {
	var nik string
	return nik, h.DB.QueryRow(r.Context(), "SELECT nik FROM penduduk WHERE id=$1", id).Scan(&nik) == nil
}

// bukaKTP membaca & mendekripsi berkas KTP; menulis galat ke klien dan mengembalikan ok=false bila gagal.
func (h *Handler) bukaKTP(w http.ResponseWriter, r *http.Request) (id int64, sisi, tipe string, plain []byte, ok bool) {
	id, ok1 := app.IDParam(r, "id")
	sisi, ok2 := sisiParam(r)
	if !ok1 || !ok2 {
		httpx.Err(w, r, 400, "invalid_id")
		return
	}
	var data []byte
	var nik string
	err := h.DB.QueryRow(r.Context(), `SELECT k.tipe, k.data, p.nik FROM penduduk_ktp k JOIN penduduk p ON p.id=k.penduduk_id
		WHERE k.penduduk_id=$1 AND k.sisi=$2`, id, sisi).Scan(&tipe, &data, &nik)
	if errors.Is(err, pgx.ErrNoRows) {
		httpx.Err(w, r, 404, "ktp_not_found")
		return
	}
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	if plain, err = crypt.Open(nik, data, ktpAAD(id, sisi)); err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	return id, sisi, tipe, plain, true
}

// GetKTP mengirim KTP yang sudah didekripsi dan diberi watermark (JPEG) untuk tampilan. Berkas asli
// hanya keluar lewat UnduhKTP. Otentikasi via header; klien mengambilnya sebagai blob.
func (h *Handler) GetKTP(w http.ResponseWriter, r *http.Request) {
	_, _, _, plain, ok := h.bukaKTP(w, r)
	if !ok {
		return
	}
	plain, err := beriWatermark(plain)
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	w.Header().Set("Content-Type", "image/jpeg")
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Write(plain)
}

var ekstensiKTP = map[string]string{"image/jpeg": "jpg", "image/png": "png", "image/webp": "webp"}

// UnduhKTP mengirim berkas KTP asli (tanpa watermark) sebagai lampiran. Dibatasi level 3 pada rute
// dan setiap unduhan dicatat di audit_log.
func (h *Handler) UnduhKTP(w http.ResponseWriter, r *http.Request) {
	id, sisi, tipe, plain, ok := h.bukaKTP(w, r)
	if !ok {
		return
	}
	if _, err := h.DB.Exec(r.Context(), "INSERT INTO audit_log(user_id,aksi,entitas,entitas_id,data) VALUES($1,'unduh_ktp','penduduk',$2,$3)",
		auth.From(r.Context()).UserID, strconv.FormatInt(id, 10), map[string]string{"sisi": sisi}); err != nil {
		httpx.Err(w, r, 500, "internal_error") // tanpa jejak audit, jangan serahkan berkasnya
		return
	}
	w.Header().Set("Content-Type", tipe)
	w.Header().Set("Content-Disposition", `attachment; filename="ktp-`+strconv.FormatInt(id, 10)+"-"+sisi+"."+ekstensiKTP[tipe]+`"`)
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Write(plain)
}

// PutKTP menyimpan/mengganti KTP. Badan permintaan = berkas gambar mentah (JPEG/PNG/WebP, maks 4 MB).
func (h *Handler) PutKTP(w http.ResponseWriter, r *http.Request) {
	id, ok := app.IDParam(r, "id")
	sisi, ok2 := sisiParam(r)
	if !ok || !ok2 {
		httpx.Err(w, r, 400, "invalid_id")
		return
	}
	data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxKTP+1))
	if err != nil || len(data) == 0 || len(data) > maxKTP {
		httpx.Err(w, r, 422, "bad_request")
		return
	}
	tipe := http.DetectContentType(data) // jangan percaya header klien
	if !fotoTypes[tipe] {
		httpx.Err(w, r, 422, "bad_request")
		return
	}
	nik, found := h.nikOf(r, id)
	if !found {
		httpx.Err(w, r, 404, "penduduk_not_found")
		return
	}
	sealed, err := crypt.Seal(nik, data, ktpAAD(id, sisi))
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	if _, err = h.DB.Exec(r.Context(), `INSERT INTO penduduk_ktp(penduduk_id,sisi,tipe,ukuran,diunggah_oleh,data) VALUES($1,$2,$3,$4,$5,$6)
		ON CONFLICT (penduduk_id,sisi) DO UPDATE SET tipe=EXCLUDED.tipe, ukuran=EXCLUDED.ukuran, diunggah_oleh=EXCLUDED.diunggah_oleh, data=EXCLUDED.data, updated_at=now()`,
		id, sisi, tipe, len(data), auth.From(r.Context()).UserID, sealed); err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) DeleteKTP(w http.ResponseWriter, r *http.Request) {
	id, ok := app.IDParam(r, "id")
	sisi, ok2 := sisiParam(r)
	if !ok || !ok2 {
		httpx.Err(w, r, 400, "invalid_id")
		return
	}
	if _, err := h.DB.Exec(r.Context(), "DELETE FROM penduduk_ktp WHERE penduduk_id=$1 AND sisi=$2", id, sisi); err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
