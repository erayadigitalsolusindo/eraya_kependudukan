package desa

import (
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"github.com/erakependudukan/backend/internal/app"
	"github.com/erakependudukan/backend/internal/httpx"
	"github.com/erakependudukan/backend/internal/tenant"
	"golang.org/x/crypto/bcrypt"
)

var reUsername = regexp.MustCompile(`^[a-z0-9._-]{3,50}$`)

type desaIn struct {
	NamaDesa  string `json:"nama_desa"`
	KodeDesa  string `json:"kode_desa"`
	Kecamatan string `json:"kecamatan"`
	Kabupaten string `json:"kabupaten"`
	Provinsi  string `json:"provinsi"`
	Aktif     *bool  `json:"aktif"`
	// Zona waktu desa (Asia/Jakarta=WIB, Asia/Makassar=WITA, Asia/Jayapura=WIT); kosong = WIB saat membuat, tidak diubah saat memperbarui.
	ZonaWaktu string `json:"zona_waktu"`

	// hanya saat membuat desa: akun administrator desa pertama
	AdminUsername string `json:"admin_username"`
	AdminNama     string `json:"admin_nama"`
	AdminPassword string `json:"admin_password"`
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	rows, err := h.DB.Query(r.Context(), `SELECT id, nama_desa, coalesce(kode_desa,''), coalesce(kecamatan,''), coalesce(kabupaten,''), coalesce(provinsi,''), aktif, zona_waktu
		FROM desa ORDER BY nama_desa`)
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var id int
		var nama, kode, kec, kab, prov, zona string
		var aktif bool
		if err := rows.Scan(&id, &nama, &kode, &kec, &kab, &prov, &aktif, &zona); err != nil {
			httpx.Err(w, r, 500, "internal_error")
			return
		}
		out = append(out, map[string]any{"id": id, "nama_desa": nama, "kode_desa": kode, "kecamatan": kec, "kabupaten": kab, "provinsi": prov, "aktif": aktif, "zona_waktu": zona})
	}
	httpx.JSON(w, 200, out)
}

// Create membuat desa baru beserta akun administrator desa (grup Administrator) dalam satu transaksi.
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var in desaIn
	if httpx.Decode(r, &in) != nil {
		httpx.Err(w, r, 400, "bad_request")
		return
	}
	in.NamaDesa, in.AdminUsername = strings.TrimSpace(in.NamaDesa), strings.ToLower(strings.TrimSpace(in.AdminUsername))
	if in.ZonaWaktu == "" {
		in.ZonaWaktu = tenant.DefaultZone
	}
	if in.NamaDesa == "" || len(in.NamaDesa) > 100 || !reUsername.MatchString(in.AdminUsername) || len(in.AdminPassword) < 8 || len(in.AdminPassword) > 72 || !tenant.ValidZone(in.ZonaWaktu) {
		httpx.Err(w, r, 422, "desa_input_invalid")
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(in.AdminPassword), bcrypt.DefaultCost)
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	adminNama := strings.TrimSpace(in.AdminNama)
	if adminNama == "" {
		adminNama = "Administrator " + in.NamaDesa
	}
	tx, err := h.DB.Begin(r.Context())
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	defer tx.Rollback(r.Context())
	var id int
	err = tx.QueryRow(r.Context(), `INSERT INTO desa(nama_desa,kode_desa,kecamatan,kabupaten,provinsi,zona_waktu)
		VALUES($1,nullif($2,''),nullif($3,''),nullif($4,''),nullif($5,''),$6) RETURNING id`,
		in.NamaDesa, strings.TrimSpace(in.KodeDesa), in.Kecamatan, in.Kabupaten, in.Provinsi, in.ZonaWaktu).Scan(&id)
	if app.UniqueName(err) != "" {
		httpx.Err(w, r, 409, "kode_desa_taken")
		return
	}
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	if _, err = tx.Exec(r.Context(), `INSERT INTO users(username,password_hash,nama,grup_id,desa_id)
		VALUES($1,$2,$3,(SELECT id FROM grup WHERE nama='Administrator'),$4)`, in.AdminUsername, string(hash), adminNama, id); err != nil {
		if app.UniqueName(err) != "" {
			httpx.Err(w, r, 409, "username_taken")
			return
		}
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	if err = tx.Commit(r.Context()); err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	httpx.JSON(w, 201, map[string]any{"id": id})
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	id, ok := app.IDParam(r, "id")
	var in desaIn
	if !ok || httpx.Decode(r, &in) != nil || strings.TrimSpace(in.NamaDesa) == "" || len(in.NamaDesa) > 100 || (in.ZonaWaktu != "" && !tenant.ValidZone(in.ZonaWaktu)) {
		httpx.Err(w, r, 422, "desa_input_invalid")
		return
	}
	tag, err := h.DB.Exec(r.Context(), `UPDATE desa SET nama_desa=$1, kode_desa=nullif($2,''), kecamatan=nullif($3,''), kabupaten=nullif($4,''),
		provinsi=nullif($5,''), aktif=coalesce($6, aktif), zona_waktu=coalesce(nullif($7,''), zona_waktu), updated_at=now() WHERE id=$8`,
		strings.TrimSpace(in.NamaDesa), strings.TrimSpace(in.KodeDesa), in.Kecamatan, in.Kabupaten, in.Provinsi, in.Aktif, in.ZonaWaktu, id)
	if app.UniqueName(err) != "" {
		httpx.Err(w, r, 409, "kode_desa_taken")
		return
	}
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	if tag.RowsAffected() == 0 {
		httpx.Err(w, r, 404, "desa_not_found")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// Delete menghapus desa beserta SELURUH datanya (wilayah, keluarga, penduduk, log, surat, kas, aduan, pengguna, grup, audit)
// dalam satu transaksi. Wajib ?konfirmasi=<nama desa> persis, supaya tidak terhapus karena salah klik/panggilan.
func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	id, ok := app.IDParam(r, "id")
	if !ok {
		httpx.Err(w, r, 400, "invalid_id")
		return
	}
	ctx := r.Context()
	var nama string
	if err := h.DB.QueryRow(tenant.With(ctx, 0), "SELECT nama_desa FROM desa WHERE id=$1", id).Scan(&nama); err != nil {
		httpx.Err(w, r, 404, "desa_not_found")
		return
	}
	if r.URL.Query().Get("konfirmasi") != nama {
		httpx.Err(w, r, 422, "desa_delete_confirm")
		return
	}
	tx, err := h.DB.Begin(ctx)
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	defer tx.Rollback(ctx)
	// RLS memakai app.desa_id: arahkan transaksi ini ke desa yang dihapus (berlaku hanya selama transaksi).
	if _, err := tx.Exec(ctx, "SELECT set_config('app.desa_id', $1, true)", strconv.FormatInt(id, 10)); err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	// Urutan: rujukan silang dilepas dulu, lalu anak sebelum induk, pengguna/grup terakhir.
	for _, s := range []string{
		"DELETE FROM aduan",
		"DELETE FROM aduan_counter",
		"DELETE FROM iuran_tagihan",
		"DELETE FROM kas_transaksi",
		"DELETE FROM iuran_jenis",
		"UPDATE wilayah SET kepala_penduduk_id=NULL",
		"UPDATE keluarga SET kepala_penduduk_id=NULL",
		"UPDATE penduduk SET rumah_tangga_id=NULL",
		"DELETE FROM log_keluarga",
		"DELETE FROM log_penduduk",
		"DELETE FROM surat_arsip",
		"DELETE FROM surat_counter",
		"DELETE FROM penduduk",
		"DELETE FROM keluarga",
		"DELETE FROM rumah_tangga",
		"DELETE FROM wilayah",
		"DELETE FROM impor_batch",
		"DELETE FROM pamong",
		"DELETE FROM pekerjaan_kustom",
		"DELETE FROM audit_log",
		"DELETE FROM surat_template WHERE desa_id=" + strconv.FormatInt(id, 10),
		"DELETE FROM users WHERE desa_id=" + strconv.FormatInt(id, 10),
		"DELETE FROM grup WHERE desa_id=" + strconv.FormatInt(id, 10),
		"DELETE FROM desa WHERE id=" + strconv.FormatInt(id, 10),
	} {
		if _, err := tx.Exec(ctx, s); err != nil {
			httpx.Err(w, r, 500, "internal_error")
			return
		}
	}
	if err := tx.Commit(ctx); err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
