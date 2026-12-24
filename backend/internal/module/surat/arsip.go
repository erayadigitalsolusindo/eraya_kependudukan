package surat

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/erakependudukan/backend/internal/app"
	"github.com/erakependudukan/backend/internal/auth"
	"github.com/erakependudukan/backend/internal/httpx"
	"github.com/erakependudukan/backend/internal/platform"
	"github.com/erakependudukan/backend/internal/tenant"
	"github.com/jackc/pgx/v5"
)

type suratIn struct {
	TemplateID int64             `json:"template_id"`
	PendudukID int64             `json:"penduduk_id"`
	PamongID   int64             `json:"pamong_id"`
	Tanggal    string            `json:"tanggal"`
	Isian      map[string]string `json:"isian"`
}

// parseTanggal: default hari ini menurut zona desa (`hari`); tidak boleh melewati besok (selisih zona waktu).
func parseTanggal(s string, hari time.Time) (time.Time, bool) {
	if strings.TrimSpace(s) == "" {
		return time.Date(hari.Year(), hari.Month(), hari.Day(), 0, 0, 0, 0, time.UTC), true
	}
	t, err := time.Parse("2006-01-02", s)
	if err != nil || t.After(hari.Add(48*time.Hour)) || t.Year() < 2000 {
		return time.Time{}, false
	}
	return t, true
}

func (h *Handler) loadPamong(ctx context.Context, q querier, id int64) (penandatangan, bool) {
	var p penandatangan
	err := q.QueryRow(ctx, "SELECT nama, jabatan, coalesce(nip,'') FROM pamong WHERE id=$1 AND aktif", id).Scan(&p.Nama, &p.Jabatan, &p.NIP)
	return p, err == nil
}

// prepared: hasil validasi input surat.
type prepared struct {
	tpl     *tplRow
	pem     *pemohon
	tanggal time.Time
	isian   map[string]string
	ttd     penandatangan
	pamong  int64
}

func (h *Handler) prepare(ctx context.Context, q querier, in suratIn) (*prepared, string) {
	tanggal, ok := parseTanggal(in.Tanggal, tenant.Now(ctx))
	if !ok {
		return nil, "surat_date_invalid"
	}
	t, err := loadTemplate(ctx, q, in.TemplateID)
	if err != nil {
		return nil, "template_not_found"
	}
	if !t.Aktif {
		return nil, "template_inactive"
	}
	pem, err := loadPemohon(ctx, q, in.PendudukID)
	if err != nil {
		return nil, "penduduk_not_found"
	}
	if !pem.Hidup {
		return nil, "penduduk_not_alive"
	}
	p := &prepared{tpl: t, pem: pem, tanggal: tanggal, isian: bersihIsian(t.Isian, in.Isian)}
	if in.PamongID != 0 {
		ttd, ok := h.loadPamong(ctx, q, in.PamongID)
		if !ok {
			return nil, "pamong_not_found"
		}
		p.ttd, p.pamong = ttd, in.PamongID
	}
	return p, ""
}

// previewHTML merender isi (tanpa pembungkus halaman) untuk pratinjau/konsep.
func (h *Handler) previewHTML(ctx context.Context, q querier, p *prepared, nomor string) (string, error) {
	profil, err := loadProfil(ctx, q, tenant.From(ctx))
	if err != nil {
		return "", err
	}
	vals, multi, err := buildValues(ctx, q, *p.tpl, p.pem.ID, p.tanggal, nomor, p.ttd, profil, p.isian)
	if err != nil {
		return "", err
	}
	return render(p.tpl.HTML, vals, multi), nil
}

const nomorBelum = "…/…/…"

// Preview: render tanpa menyimpan.
func (h *Handler) Preview(w http.ResponseWriter, r *http.Request) {
	var in suratIn
	if httpx.Decode(r, &in) != nil {
		httpx.Err(w, r, 400, "bad_request")
		return
	}
	p, code := h.prepare(r.Context(), h.DB, in)
	if code != "" {
		httpx.Err(w, r, statusFor(code), code)
		return
	}
	body, err := h.previewHTML(r.Context(), h.DB, p, nomorBelum)
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	httpx.JSON(w, 200, map[string]any{"dokumen": wrapDoc(body, p.tpl.layout())})
}

func statusFor(code string) int {
	switch code {
	case "template_not_found", "penduduk_not_found", "pamong_not_found", "surat_not_found":
		return 404
	case "internal_error":
		return 500
	}
	return 422
}

func layoutJSON(l layout) []byte { b, _ := json.Marshal(l); return b }

// CreateDraft menyimpan konsep surat.
func (h *Handler) CreateDraft(w http.ResponseWriter, r *http.Request) {
	var in suratIn
	if httpx.Decode(r, &in) != nil {
		httpx.Err(w, r, 400, "bad_request")
		return
	}
	p, code := h.prepare(r.Context(), h.DB, in)
	if code != "" {
		httpx.Err(w, r, statusFor(code), code)
		return
	}
	iso, _ := json.Marshal(p.isian)
	var id int64
	err := h.DB.QueryRow(r.Context(), `INSERT INTO surat_arsip(tahun,tanggal,template_id,template_kode,template_nama,tata_letak,penduduk_id,pemohon_nama,pemohon_nik,
		pamong_id,penandatangan_nama,penandatangan_jabatan,penandatangan_nip,isian,dibuat_oleh)
		VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,nullif($10,0),nullif($11,''),nullif($12,''),nullif($13,''),$14,$15) RETURNING id`,
		p.tanggal.Year(), p.tanggal, p.tpl.ID, p.tpl.Kode, p.tpl.Nama, layoutJSON(p.tpl.layout()), p.pem.ID, p.pem.Nama, p.pem.NIK,
		p.pamong, p.ttd.Nama, p.ttd.Jabatan, p.ttd.NIP, iso, auth.From(r.Context()).UserID).Scan(&id)
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	httpx.JSON(w, 201, map[string]any{"id": id})
}

// UpdateDraft mengubah konsep (hanya status konsep).
func (h *Handler) UpdateDraft(w http.ResponseWriter, r *http.Request) {
	id, ok := app.IDParam(r, "id")
	var in suratIn
	if !ok || httpx.Decode(r, &in) != nil {
		httpx.Err(w, r, 400, "bad_request")
		return
	}
	tx, err := h.DB.Begin(r.Context())
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	defer tx.Rollback(r.Context())
	var status string
	if err := tx.QueryRow(r.Context(), "SELECT status FROM surat_arsip WHERE id=$1 FOR UPDATE", id).Scan(&status); err != nil {
		httpx.Err(w, r, 404, "surat_not_found")
		return
	}
	if status != "konsep" {
		httpx.Err(w, r, 409, "surat_not_draft")
		return
	}
	p, code := h.prepare(r.Context(), tx, in)
	if code != "" {
		httpx.Err(w, r, statusFor(code), code)
		return
	}
	iso, _ := json.Marshal(p.isian)
	if _, err = tx.Exec(r.Context(), `UPDATE surat_arsip SET tahun=$2,tanggal=$3,template_id=$4,template_kode=$5,template_nama=$6,tata_letak=$7,penduduk_id=$8,pemohon_nama=$9,pemohon_nik=$10,
		pamong_id=nullif($11,0),penandatangan_nama=nullif($12,''),penandatangan_jabatan=nullif($13,''),penandatangan_nip=nullif($14,''),isian=$15,updated_at=now() WHERE id=$1`,
		id, p.tanggal.Year(), p.tanggal, p.tpl.ID, p.tpl.Kode, p.tpl.Nama, layoutJSON(p.tpl.layout()), p.pem.ID, p.pem.Nama, p.pem.NIK,
		p.pamong, p.ttd.Nama, p.ttd.Jabatan, p.ttd.NIP, iso); err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	if err = tx.Commit(r.Context()); err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) DeleteDraft(w http.ResponseWriter, r *http.Request) {
	id, ok := app.IDParam(r, "id")
	if !ok {
		httpx.Err(w, r, 400, "invalid_id")
		return
	}
	tag, err := h.DB.Exec(r.Context(), "DELETE FROM surat_arsip WHERE id=$1 AND status='konsep'", id)
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	if tag.RowsAffected() == 0 {
		httpx.Err(w, r, 409, "surat_not_draft")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

type arsipRow struct {
	ID                  int64
	Tahun               int
	Tanggal             time.Time
	Status              string
	TemplateID          *int64
	TemplateKode        string
	TemplateNama        string
	TataLetak           []byte
	PendudukID          int64
	PemohonNama         string
	PemohonNIK          string
	PamongID            *int64
	TTDNama, TTDJabatan *string
	TTDNIP              *string
	Isian               []byte
	NomorSurat          *string
	IsiHTML             *string
	AlasanBatal         *string
	DiterbitkanAt       *time.Time
}

const arsipCols = `id, tahun, tanggal, status, template_id, template_kode, template_nama, tata_letak, penduduk_id, pemohon_nama, pemohon_nik, pamong_id,
	penandatangan_nama, penandatangan_jabatan, penandatangan_nip, isian, nomor_surat, isi_html, alasan_batal, diterbitkan_at`

func scanArsip(row pgx.Row) (*arsipRow, error) {
	var a arsipRow
	err := row.Scan(&a.ID, &a.Tahun, &a.Tanggal, &a.Status, &a.TemplateID, &a.TemplateKode, &a.TemplateNama, &a.TataLetak, &a.PendudukID, &a.PemohonNama, &a.PemohonNIK,
		&a.PamongID, &a.TTDNama, &a.TTDJabatan, &a.TTDNIP, &a.Isian, &a.NomorSurat, &a.IsiHTML, &a.AlasanBatal, &a.DiterbitkanAt)
	return &a, err
}

func str(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

func (a *arsipRow) layout() layout {
	var l layout
	json.Unmarshal(a.TataLetak, &l)
	if l.Ukuran == "" {
		l = layout{Bahasa: "id", Ukuran: "A4", Orientasi: "portrait", Atas: 20, Kanan: 20, Bawah: 20, Kiri: 20}
	}
	return l
}

// List: arsip dengan filter status, tahun, cari (nama/nomor), halaman.
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	page, _ := strconv.Atoi(q.Get("page"))
	if page < 1 {
		page = 1
	}
	const size = 20
	args := []any{}
	where := []string{"true"}
	add := func(cond string, v any) {
		args = append(args, v)
		where = append(where, strings.ReplaceAll(cond, "?", "$"+strconv.Itoa(len(args))))
	}
	if s := q.Get("status"); s == "konsep" || s == "terbit" || s == "batal" {
		add("status=?", s)
	}
	if y, err := strconv.Atoi(q.Get("tahun")); err == nil && y > 1999 {
		add("tahun=?", y)
	}
	if c := strings.TrimSpace(q.Get("cari")); c != "" {
		args = append(args, "%"+c+"%")
		where = append(where, fmt.Sprintf("(pemohon_nama ILIKE $%d OR nomor_surat ILIKE $%d OR pemohon_nik LIKE $%d)", len(args), len(args), len(args)))
	}
	cond := strings.Join(where, " AND ")
	var total int
	h.DB.QueryRow(r.Context(), "SELECT count(*) FROM surat_arsip WHERE "+cond, args...).Scan(&total)
	n := len(args)
	args = append(args, size, (page-1)*size)
	rows, err := h.DB.Query(r.Context(), fmt.Sprintf(`SELECT id, tanggal::text, status, coalesce(nomor_surat,''), template_nama, pemohon_nama, pemohon_nik, coalesce(penandatangan_nama,'')
		FROM surat_arsip WHERE %s ORDER BY tanggal DESC, id DESC LIMIT $%d OFFSET $%d`, cond, n+1, n+2), args...)
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	defer rows.Close()
	data := []map[string]any{}
	for rows.Next() {
		var id int64
		var tgl, status, nomor, tpl, nama, nik, ttd string
		if err := rows.Scan(&id, &tgl, &status, &nomor, &tpl, &nama, &nik, &ttd); err != nil {
			httpx.Err(w, r, 500, "internal_error")
			return
		}
		data = append(data, map[string]any{"id": id, "tanggal": tgl, "status": status, "nomor_surat": nomor, "template": tpl, "pemohon_nama": nama, "pemohon_nik": nik, "penandatangan": ttd})
	}
	httpx.JSON(w, 200, map[string]any{"data": data, "total": total, "page": page, "size": size})
}

// dokumen: dokumen HTML lengkap untuk tampilan/cetak (snapshot bila sudah terbit; pratinjau langsung bila konsep).
func (h *Handler) dokumen(ctx context.Context, a *arsipRow) (string, error) {
	if a.IsiHTML != nil {
		return wrapDoc(*a.IsiHTML, a.layout()), nil
	}
	if a.TemplateID == nil {
		return "", errors.New("template tidak ada")
	}
	t, err := loadTemplate(ctx, h.DB, *a.TemplateID)
	if err != nil {
		return "", err
	}
	iso := map[string]string{}
	json.Unmarshal(a.Isian, &iso)
	p := &prepared{tpl: t, pem: &pemohon{ID: a.PendudukID, NIK: a.PemohonNIK, Nama: a.PemohonNama}, tanggal: a.Tanggal, isian: bersihIsian(t.Isian, iso),
		ttd: penandatangan{str(a.TTDNama), str(a.TTDJabatan), str(a.TTDNIP)}}
	body, err := h.previewHTML(ctx, h.DB, p, nomorBelum)
	if err != nil {
		return "", err
	}
	return wrapDoc(body, t.layout()), nil
}

func (h *Handler) getArsip(w http.ResponseWriter, r *http.Request) (*arsipRow, bool) {
	id, ok := app.IDParam(r, "id")
	if !ok {
		httpx.Err(w, r, 400, "invalid_id")
		return nil, false
	}
	a, err := scanArsip(h.DB.QueryRow(r.Context(), "SELECT "+arsipCols+" FROM surat_arsip WHERE id=$1", id))
	if err != nil {
		httpx.Err(w, r, 404, "surat_not_found")
		return nil, false
	}
	return a, true
}

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	a, ok := h.getArsip(w, r)
	if !ok {
		return
	}
	doc, _ := h.dokumen(r.Context(), a)
	iso := map[string]string{}
	json.Unmarshal(a.Isian, &iso)
	httpx.JSON(w, 200, map[string]any{
		"id": a.ID, "status": a.Status, "tanggal": a.Tanggal.Format("2006-01-02"), "template_id": a.TemplateID, "template_kode": a.TemplateKode,
		"template_nama": a.TemplateNama, "penduduk_id": a.PendudukID, "pemohon_nama": a.PemohonNama, "pemohon_nik": a.PemohonNIK, "pamong_id": a.PamongID,
		"penandatangan_nama": str(a.TTDNama), "penandatangan_jabatan": str(a.TTDJabatan), "isian": iso, "nomor_surat": str(a.NomorSurat),
		"alasan_batal": str(a.AlasanBatal), "diterbitkan_at": a.DiterbitkanAt, "dokumen": doc,
	})
}

// Terbitkan memberi nomor (atomik per desa/tahun/lingkup) dan menyimpan snapshot isi final.
func (h *Handler) Terbitkan(w http.ResponseWriter, r *http.Request) {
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
	a, err := scanArsip(tx.QueryRow(ctx, "SELECT "+arsipCols+" FROM surat_arsip WHERE id=$1 FOR UPDATE", id))
	if err != nil {
		httpx.Err(w, r, 404, "surat_not_found")
		return
	}
	if a.Status != "konsep" {
		httpx.Err(w, r, 409, "surat_not_draft")
		return
	}
	if a.TemplateID == nil || a.PamongID == nil {
		httpx.Err(w, r, 422, "surat_pamong_required")
		return
	}
	t, err := loadTemplate(ctx, tx, *a.TemplateID)
	if err != nil {
		httpx.Err(w, r, 404, "template_not_found")
		return
	}
	if !t.Aktif {
		httpx.Err(w, r, 422, "template_inactive")
		return
	}
	iso := map[string]string{}
	json.Unmarshal(a.Isian, &iso)
	iso = bersihIsian(t.Isian, iso)
	if miss := isianKurang(t.Isian, iso); miss != "" {
		httpx.ErrP(w, r, 422, "surat_isian_required", map[string]string{"field": miss})
		return
	}
	pem, err := loadPemohon(ctx, tx, a.PendudukID)
	if err != nil || !pem.Hidup {
		httpx.Err(w, r, 422, "penduduk_not_alive")
		return
	}
	ttd, ok := h.loadPamong(ctx, tx, *a.PamongID)
	if !ok {
		httpx.Err(w, r, 422, "pamong_not_found")
		return
	}
	profil, err := loadProfil(ctx, tx, tenant.From(ctx))
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	scope := ""
	if t.NomorPerJenis {
		scope = strconv.FormatInt(t.ID, 10)
	}
	var urut int
	if err = tx.QueryRow(ctx, `INSERT INTO surat_counter(tahun,scope,terakhir) VALUES($1,$2,1)
		ON CONFLICT (desa_id,tahun,scope) DO UPDATE SET terakhir = surat_counter.terakhir + 1 RETURNING terakhir`, a.Tahun, scope).Scan(&urut); err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	desaLabel := profil.KodeDesa
	if desaLabel == "" {
		desaLabel = profil.NamaDesa
	}
	nomor := formatNomor(t.FormatNomor, urut, a.Tanggal.Year(), int(a.Tanggal.Month()), a.Tanggal.Day(), t.Kode, desaLabel)
	vals, multi, err := buildValues(ctx, tx, *t, a.PendudukID, a.Tanggal, nomor, ttd, profil, iso)
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	body := render(t.HTML, vals, multi)
	uid := auth.From(ctx).UserID
	if _, err = tx.Exec(ctx, `UPDATE surat_arsip SET status='terbit', nomor_scope=$2, nomor_urut=$3, nomor_surat=$4, isi_html=$5, tata_letak=$6, isian=$7,
		template_kode=$8, template_nama=$9, penandatangan_nama=$10, penandatangan_jabatan=$11, penandatangan_nip=nullif($12,''),
		pemohon_nama=$13, pemohon_nik=$14, diterbitkan_oleh=$15, diterbitkan_at=now(), updated_at=now() WHERE id=$1`,
		id, scope, urut, nomor, body, layoutJSON(t.layout()), mustJSON(iso), t.Kode, t.Nama, ttd.Nama, ttd.Jabatan, ttd.NIP, pem.Nama, pem.NIK, uid); err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	if err = tx.Commit(ctx); err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	httpx.JSON(w, 200, map[string]any{"nomor_surat": nomor})
}

func mustJSON(v any) []byte { b, _ := json.Marshal(v); return b }

// Batal membatalkan surat yang sudah terbit (nomor tetap tercatat, tidak dipakai ulang).
func (h *Handler) Batal(w http.ResponseWriter, r *http.Request) {
	id, ok := app.IDParam(r, "id")
	var in struct {
		Alasan string `json:"alasan"`
	}
	if !ok || httpx.Decode(r, &in) != nil {
		httpx.Err(w, r, 400, "bad_request")
		return
	}
	in.Alasan = strings.TrimSpace(in.Alasan)
	if in.Alasan == "" || len(in.Alasan) > 300 {
		httpx.Err(w, r, 422, "surat_cancel_reason_required")
		return
	}
	tx, err := h.DB.Begin(r.Context())
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	defer tx.Rollback(r.Context())
	var nomor string
	err = tx.QueryRow(r.Context(), `UPDATE surat_arsip SET status='batal', alasan_batal=$2, updated_at=now() WHERE id=$1 AND status='terbit' RETURNING nomor_surat`, id, in.Alasan).Scan(&nomor)
	if errors.Is(err, pgx.ErrNoRows) {
		httpx.Err(w, r, 409, "surat_not_cancellable")
		return
	}
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	tx.Exec(r.Context(), "INSERT INTO audit_log(user_id,aksi,entitas,entitas_id,data) VALUES($1,'batal_surat','surat',$2,$3)",
		auth.From(r.Context()).UserID, strconv.FormatInt(id, 10), mustJSON(map[string]string{"nomor_surat": nomor, "alasan": in.Alasan}))
	if err = tx.Commit(r.Context()); err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// issued memuat arsip yang berstatus terbit (untuk cetak/PDF).
func (h *Handler) issued(w http.ResponseWriter, r *http.Request) (*arsipRow, string, bool) {
	a, ok := h.getArsip(w, r)
	if !ok {
		return nil, "", false
	}
	if a.Status != "terbit" || a.IsiHTML == nil {
		httpx.Err(w, r, 409, "surat_not_issued")
		return nil, "", false
	}
	return a, wrapDoc(*a.IsiHTML, a.layout()), true
}

// Cetak mengembalikan dokumen HTML siap cetak (@page sesuai template); klien membukanya dan mencetak/menyimpan PDF.
func (h *Handler) Cetak(w http.ResponseWriter, r *http.Request) {
	_, doc, ok := h.issued(w, r)
	if !ok {
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write([]byte(doc))
}

// PDF membuat berkas PDF lewat layanan Gotenberg (bila dikonfigurasi).
func (h *Handler) PDF(w http.ResponseWriter, r *http.Request) {
	a, doc, ok := h.issued(w, r)
	if !ok {
		return
	}
	if h.Deps.PDF == nil || !h.Deps.PDF.Enabled() {
		httpx.Err(w, r, 501, "pdf_unavailable")
		return
	}
	pdf, err := h.Deps.PDF.HTMLToPDF(r.Context(), doc)
	if err != nil {
		if errors.Is(err, platform.ErrPDFDisabled) {
			httpx.Err(w, r, 501, "pdf_unavailable")
			return
		}
		httpx.Err(w, r, 502, "pdf_failed")
		return
	}
	name := strings.NewReplacer("/", "-", "\\", "-", " ", "_", `"`, "").Replace(str(a.NomorSurat))
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`inline; filename="%s.pdf"`, name))
	w.Write(pdf)
}
