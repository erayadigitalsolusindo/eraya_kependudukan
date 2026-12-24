package surat

import (
	"net/http"
	"strings"

	"github.com/erakependudukan/backend/internal/app"
	"github.com/erakependudukan/backend/internal/httpx"
	"github.com/erakependudukan/backend/internal/tenant"
)

// ---------------------------------------------------------------- perangkat desa (penandatangan)

type pamongIn struct {
	Nama    string `json:"nama"`
	Jabatan string `json:"jabatan"`
	NIP     string `json:"nip"`
	Aktif   *bool  `json:"aktif"`
	Urut    int    `json:"urut"`
}

func (in *pamongIn) ok() bool {
	in.Nama, in.Jabatan, in.NIP = strings.TrimSpace(in.Nama), strings.TrimSpace(in.Jabatan), strings.TrimSpace(in.NIP)
	return in.Nama != "" && len(in.Nama) <= 100 && in.Jabatan != "" && len(in.Jabatan) <= 100 && len(in.NIP) <= 30 && in.Urut >= 0 && in.Urut < 1000
}

func (h *Handler) ListPamong(w http.ResponseWriter, r *http.Request) {
	rows, err := h.DB.Query(r.Context(), "SELECT id, nama, jabatan, coalesce(nip,''), aktif, urut FROM pamong ORDER BY aktif DESC, urut, nama")
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var id int64
		var nama, jabatan, nip string
		var aktif bool
		var urut int
		rows.Scan(&id, &nama, &jabatan, &nip, &aktif, &urut)
		out = append(out, map[string]any{"id": id, "nama": nama, "jabatan": jabatan, "nip": nip, "aktif": aktif, "urut": urut})
	}
	httpx.JSON(w, 200, out)
}

func (h *Handler) CreatePamong(w http.ResponseWriter, r *http.Request) {
	var in pamongIn
	if httpx.Decode(r, &in) != nil || !in.ok() {
		httpx.Err(w, r, 422, "pamong_input_invalid")
		return
	}
	var id int64
	if err := h.DB.QueryRow(r.Context(), "INSERT INTO pamong(nama,jabatan,nip,urut) VALUES($1,$2,nullif($3,''),$4) RETURNING id", in.Nama, in.Jabatan, in.NIP, in.Urut).Scan(&id); err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	httpx.JSON(w, 201, map[string]any{"id": id})
}

func (h *Handler) UpdatePamong(w http.ResponseWriter, r *http.Request) {
	id, ok := app.IDParam(r, "id")
	var in pamongIn
	if !ok || httpx.Decode(r, &in) != nil || !in.ok() {
		httpx.Err(w, r, 422, "pamong_input_invalid")
		return
	}
	tag, err := h.DB.Exec(r.Context(), "UPDATE pamong SET nama=$1, jabatan=$2, nip=nullif($3,''), urut=$4, aktif=coalesce($5, aktif) WHERE id=$6",
		in.Nama, in.Jabatan, in.NIP, in.Urut, in.Aktif, id)
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	if tag.RowsAffected() == 0 {
		httpx.Err(w, r, 404, "pamong_not_found")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) DeletePamong(w http.ResponseWriter, r *http.Request) {
	id, ok := app.IDParam(r, "id")
	if !ok {
		httpx.Err(w, r, 400, "invalid_id")
		return
	}
	var used bool
	h.DB.QueryRow(r.Context(), "SELECT EXISTS(SELECT 1 FROM surat_arsip WHERE pamong_id=$1)", id).Scan(&used)
	if used {
		httpx.Err(w, r, 409, "pamong_in_use")
		return
	}
	tag, err := h.DB.Exec(r.Context(), "DELETE FROM pamong WHERE id=$1", id)
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	if tag.RowsAffected() == 0 {
		httpx.Err(w, r, 404, "pamong_not_found")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ---------------------------------------------------------------- identitas desa (kop surat)

type profilIO struct {
	NamaDesa     string `json:"nama_desa"`
	KodeDesa     string `json:"kode_desa"`
	Kecamatan    string `json:"kecamatan"`
	Kabupaten    string `json:"kabupaten"`
	Provinsi     string `json:"provinsi"`
	AlamatKantor string `json:"alamat_kantor"`
	Telepon      string `json:"telepon"`
	Email        string `json:"email"`
}

func (h *Handler) GetProfil(w http.ResponseWriter, r *http.Request) {
	p, err := loadProfil(r.Context(), h.DB, tenant.From(r.Context()))
	if err != nil {
		httpx.Err(w, r, 404, "desa_not_found")
		return
	}
	httpx.JSON(w, 200, profilIO(p))
}

func (h *Handler) UpdateProfil(w http.ResponseWriter, r *http.Request) {
	var in profilIO
	if httpx.Decode(r, &in) != nil {
		httpx.Err(w, r, 400, "bad_request")
		return
	}
	in.NamaDesa = strings.TrimSpace(in.NamaDesa)
	for _, s := range []string{in.KodeDesa, in.Kecamatan, in.Kabupaten, in.Provinsi, in.Telepon, in.Email} {
		if len(s) > 100 {
			httpx.Err(w, r, 422, "profil_input_invalid")
			return
		}
	}
	if in.NamaDesa == "" || len(in.NamaDesa) > 100 || len(in.AlamatKantor) > 200 {
		httpx.Err(w, r, 422, "profil_input_invalid")
		return
	}
	_, err := h.DB.Exec(r.Context(), `UPDATE desa SET nama_desa=$1, kode_desa=nullif($2,''), kecamatan=nullif($3,''), kabupaten=nullif($4,''), provinsi=nullif($5,''),
		alamat_kantor=nullif($6,''), telepon=nullif($7,''), email=nullif($8,''), updated_at=now() WHERE id=$9`,
		in.NamaDesa, strings.TrimSpace(in.KodeDesa), in.Kecamatan, in.Kabupaten, in.Provinsi, in.AlamatKantor, in.Telepon, in.Email, tenant.From(r.Context()))
	if app.UniqueName(err) != "" {
		httpx.Err(w, r, 409, "kode_desa_taken")
		return
	}
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
