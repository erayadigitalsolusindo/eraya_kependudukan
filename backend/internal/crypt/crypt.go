// Package crypt mengenkripsi data sensitif penduduk (AES-256-GCM).
//
// Kunci tiap penduduk diturunkan dari kunci induk (DATA_KEY) dengan HKDF-SHA256 dan NIK sebagai konteks,
// sehingga setiap NIK memiliki kunci enkripsi berbeda; kunci induk tidak pernah disimpan di basis data.
// Bila NIK berubah, data harus dienkripsi ulang (lihat Rekey).
package crypt

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hkdf"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"strings"
	"sync"
)

const prefix = "enc:v1:"

var (
	mu     sync.RWMutex
	master []byte
)

// Init menetapkan kunci induk. Teks apa pun diterima; dipadatkan ke 32 byte dengan SHA-256.
func Init(key string) {
	h := sha256.Sum256([]byte("era-data-key|" + key))
	mu.Lock()
	master = h[:]
	mu.Unlock()
}

func keyFor(nik string) ([]byte, error) {
	mu.RLock()
	m := master
	mu.RUnlock()
	if m == nil {
		return nil, errors.New("crypt: kunci belum diinisialisasi")
	}
	return hkdf.Key(sha256.New, m, nil, "era-nik-v1:"+nik, 32)
}

func gcm(nik string) (cipher.AEAD, error) {
	k, err := keyFor(nik)
	if err != nil {
		return nil, err
	}
	b, err := aes.NewCipher(k)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(b)
}

// Seal mengenkripsi byte dengan kunci milik NIK; aad mengikat konteks (mis. id penduduk & sisi KTP).
// Hasil: nonce || ciphertext.
func Seal(nik string, plain, aad []byte) ([]byte, error) {
	g, err := gcm(nik)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, g.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}
	return g.Seal(nonce, nonce, plain, aad), nil
}

func Open(nik string, sealed, aad []byte) ([]byte, error) {
	g, err := gcm(nik)
	if err != nil {
		return nil, err
	}
	if len(sealed) < g.NonceSize() {
		return nil, errors.New("crypt: data terlalu pendek")
	}
	return g.Open(nil, sealed[:g.NonceSize()], sealed[g.NonceSize():], aad)
}

// EncryptField mengenkripsi nilai teks ("" tetap ""). Nilai yang sudah terenkripsi dibiarkan.
func EncryptField(nik, plain string) (string, error) {
	if plain == "" || strings.HasPrefix(plain, prefix) {
		return plain, nil
	}
	b, err := Seal(nik, []byte(plain), []byte(nik))
	if err != nil {
		return "", err
	}
	return prefix + base64.RawStdEncoding.EncodeToString(b), nil
}

// DecryptField membuka nilai teks terenkripsi; nilai tanpa awalan (data lama) dikembalikan apa adanya.
func DecryptField(nik, stored string) string {
	if !strings.HasPrefix(stored, prefix) {
		return stored
	}
	raw, err := base64.RawStdEncoding.DecodeString(stored[len(prefix):])
	if err != nil {
		return ""
	}
	b, err := Open(nik, raw, []byte(nik))
	if err != nil {
		return ""
	}
	return string(b)
}

// BlindIndex: hash deterministik (HMAC-SHA256, hex) untuk pencocokan nilai terenkripsi tanpa membukanya.
// Kunci turunan terpisah dari kunci enkripsi; "" menghasilkan "".
func BlindIndex(plain string) string {
	if plain == "" {
		return ""
	}
	mu.RLock()
	m := master
	mu.RUnlock()
	if m == nil {
		return ""
	}
	k, err := hkdf.Key(sha256.New, m, nil, "era-blind-index-v1", 32)
	if err != nil {
		return ""
	}
	h := hmac.New(sha256.New, k)
	h.Write([]byte(plain))
	return hex.EncodeToString(h.Sum(nil))
}

// IsEncrypted: apakah nilai sudah berformat terenkripsi.
func IsEncrypted(s string) bool { return strings.HasPrefix(s, prefix) }

// Sensitive: kolom penduduk_detail yang disimpan terenkripsi (teks bebas tanpa pencarian/rekap).
var Sensitive = []string{
	"telepon", "email", "alamat_sebelumnya", "nik_ayah", "nik_ibu",
	"akta_lahir", "akta_perkawinan", "akta_perceraian", "dokumen_paspor", "dokumen_kitas",
	"no_asuransi", "bpjs_ketenagakerjaan",
}

var sensitiveSet = func() map[string]bool {
	m := map[string]bool{}
	for _, c := range Sensitive {
		m[c] = true
	}
	return m
}()

func IsSensitive(col string) bool { return sensitiveSet[col] }
