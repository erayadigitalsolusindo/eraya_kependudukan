package penduduk

import (
	"context"
	"errors"
	"github.com/erakependudukan/backend/internal/tenant"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/erakependudukan/backend/internal/app"
	"github.com/erakependudukan/backend/internal/auth"
	"github.com/erakependudukan/backend/internal/domain"
	"github.com/erakependudukan/backend/internal/httpx"
	"github.com/erakependudukan/backend/internal/i18n"
	"github.com/jackc/pgx/v5"
)

// ImporErr satu masalah pada satu baris berkas. Kode diterjemahkan di frontend (`impor.err.<kode>`).
type ImporErr struct {
	Baris int    `json:"baris"`
	Kolom string `json:"kolom"`
	Kode  string `json:"kode"`
	Nilai string `json:"nilai,omitempty"`
}

type opsiImpor struct {
	Lewati      bool // lewati baris/KK bermasalah (default: tolak seluruh berkas)
	BuatWilayah bool // buat dusun/RW/RT yang belum ada
	NamaFile    string
}

type pbaris struct {
	No         int
	In         map[string]any
	B          built
	NoKK       string
	SHDK       int
	W          wilKey // kosong = tanpa wilayah
	WAsli      [3]string
	Errs       []ImporErr
	Skip       bool
	Contoh     map[string]string
	NIK        string
	PendudukID int64
}

type wilKey struct{ d, r, t string }

func (k wilKey) kosong() bool { return k.d == "" && k.r == "" && k.t == "" }

type rencana struct {
	Rows        []*pbaris
	Errs        []ImporErr
	Grup        map[string][]*pbaris // no_kk -> anggota (urutan berkas)
	UrutGrup    []string
	WilayahBaru [3]int // dusun, rw, rt yang akan dibuat
	OrtuLuar    int    // NIK ayah/ibu berbeda yang tidak ada di desa ini maupun di berkas (dicatat sebagai orang tua di luar desa)
	rtID        map[wilKey]int
	rwID        map[[2]string]int
	dusunID     map[string]int
}

func (p *pbaris) err(kolom, kode, nilai string) {
	p.Errs = append(p.Errs, ImporErr{Baris: p.No, Kolom: kolom, Kode: kode, Nilai: potong(nilai, 40)})
}

// periksaBaris memvalidasi satu baris dengan aturan yang sama seperti input manual (build) + aturan khusus impor.
func periksaBaris(b baris) *pbaris {
	p := &pbaris{No: b.No, In: map[string]any{}, Contoh: b.Val}
	v := b.Val
	for _, k := range imporCols {
		switch k {
		case "dusun", "rw", "rt", "no_kk", "hubungan_keluarga":
			continue
		}
		p.In[k] = v[k]
	}
	nik := v["nik"]
	if reAngkaIlmiah.MatchString(nik) || reAngkaIlmiah.MatchString(v["no_kk"]) {
		col := "nik"
		if !reAngkaIlmiah.MatchString(nik) {
			col, nik = "no_kk", v["no_kk"]
		}
		p.err(col, "format_angka", nik) // Excel mengubah angka 16 digit jadi notasi ilmiah: format kolom sebagai Teks
		return p
	}
	p.NIK = nik
	if t, ok := normTgl(v["tanggal_lahir"]); ok {
		p.In["tanggal_lahir"] = t
	} else {
		p.err("tanggal_lahir", "tanggal_tak_valid", v["tanggal_lahir"])
	}
	p.In["jenis_kelamin"] = normJK(v["jenis_kelamin"])
	p.In["status_tinggal"] = strings.ToLower(v["status_tinggal"])
	for _, k := range []string{"agama", "pendidikan", "pekerjaan", "status_kawin", "golongan_darah", "warga_negara"} {
		p.In[k] = normAngka(v[k])
	}
	// Kode pekerjaan tambahan desa (>= 100) tidak diterima lewat impor: gunakan "Lainnya" lalu ajukan lewat formulir.
	if n, ok := asInt(p.In["pekerjaan"]); ok && n >= 100 {
		p.err("pekerjaan", "tidak_valid", v["pekerjaan"])
	}
	if len(p.Errs) == 0 {
		b2, err := build(p.In)
		var fe fieldError
		if errors.As(err, &fe) {
			kode := "tidak_valid"
			if strings.TrimSpace(v[fe.Field]) == "" {
				kode = "wajib"
			}
			p.err(fe.Field, kode, v[fe.Field])
		} else {
			p.B = b2
		}
	}

	// wilayah: kosong semua, atau dusun+RW+RT lengkap
	d, r, t := normNama(v["dusun"]), normNama(v["rw"]), normNama(v["rt"])
	switch {
	case d == "" && r == "" && t == "":
	case d == "" || r == "" || t == "":
		for _, c := range [][2]string{{"dusun", d}, {"rw", r}, {"rt", t}} {
			if c[1] == "" {
				p.err(c[0], "wilayah_tak_lengkap", "")
			}
		}
	default:
		p.W = wilKey{d, r, t}
		p.WAsli = [3]string{strings.Join(strings.Fields(v["dusun"]), " "), strings.Join(strings.Fields(v["rw"]), " "), strings.Join(strings.Fields(v["rt"]), " ")}
	}

	// keluarga
	p.NoKK = v["no_kk"]
	if p.NoKK != "" && !domain.ReDigits16.MatchString(p.NoKK) {
		p.err("no_kk", "tidak_valid", p.NoKK)
		p.NoKK = ""
	}
	if p.NoKK != "" {
		if n, ok := normSHDK(v["hubungan_keluarga"]); ok {
			p.SHDK = n
		} else {
			kode := "tidak_valid"
			if v["hubungan_keluarga"] == "" {
				kode = "wajib"
			}
			p.err("hubungan_keluarga", kode, v["hubungan_keluarga"])
		}
	} else if v["hubungan_keluarga"] != "" && v["no_kk"] == "" {
		p.err("no_kk", "wajib", "")
	}
	return p
}

// analisis memvalidasi seluruh baris (termasuk lintas baris & terhadap data desa) tanpa menulis apa pun.
func (h *Handler) analisis(ctx context.Context, t *tabel, o opsiImpor) (*rencana, error) {
	rc := &rencana{Grup: map[string][]*pbaris{}, rtID: map[wilKey]int{}, rwID: map[[2]string]int{}, dusunID: map[string]int{}}
	for _, b := range t.Rows {
		rc.Rows = append(rc.Rows, periksaBaris(b))
	}

	// NIK ganda di dalam berkas
	pertama := map[string]int{}
	for _, p := range rc.Rows {
		if p.NIK == "" {
			continue
		}
		if no, ada := pertama[p.NIK]; ada {
			p.err("nik", "nik_dobel_file", strconv.Itoa(no))
		} else {
			pertama[p.NIK] = p.No
		}
	}
	// NIK yang sudah terdaftar di desa ini
	if len(pertama) > 0 {
		niks := make([]string, 0, len(pertama))
		for n := range pertama {
			niks = append(niks, n)
		}
		rows, err := h.DB.Query(ctx, "SELECT nik FROM penduduk WHERE nik = ANY($1)", niks)
		if err != nil {
			return nil, err
		}
		ada := map[string]bool{}
		for rows.Next() {
			var n string
			if rows.Scan(&n) == nil {
				ada[n] = true
			}
		}
		rows.Close()
		for _, p := range rc.Rows {
			if ada[p.NIK] && pertama[p.NIK] == p.No {
				p.err("nik", "nik_terdaftar", p.NIK)
			}
		}
	}

	// NIK orang tua yang tidak ada di desa ini maupun di berkas: hanya catatan (tidak ditolak, tidak masuk laporan)
	{
		calon := map[string]bool{}
		for _, p := range rc.Rows {
			for _, k := range []string{"nik_ayah", "nik_ibu"} {
				if n, _ := p.In[k].(string); len(n) == 16 && pertama[n] == 0 {
					calon[n] = true
				}
			}
		}
		if len(calon) > 0 {
			niks := make([]string, 0, len(calon))
			for n := range calon {
				niks = append(niks, n)
			}
			rows, err := h.DB.Query(ctx, "SELECT nik FROM penduduk WHERE nik = ANY($1)", niks)
			if err != nil {
				return nil, err
			}
			for rows.Next() {
				var n string
				if rows.Scan(&n) == nil {
					delete(calon, n)
				}
			}
			rows.Close()
			rc.OrtuLuar = len(calon)
		}
	}

	// wilayah yang ada
	if err := h.muatWilayah(ctx, rc); err != nil {
		return nil, err
	}

	// kelompok KK
	for _, p := range rc.Rows {
		if p.NoKK == "" {
			continue
		}
		if _, ada := rc.Grup[p.NoKK]; !ada {
			rc.UrutGrup = append(rc.UrutGrup, p.NoKK)
		}
		rc.Grup[p.NoKK] = append(rc.Grup[p.NoKK], p)
	}
	if len(rc.UrutGrup) > 0 {
		rows, err := h.DB.Query(ctx, "SELECT no_kk FROM keluarga WHERE no_kk = ANY($1)", rc.UrutGrup)
		if err != nil {
			return nil, err
		}
		kkAda := map[string]bool{}
		for rows.Next() {
			var n string
			if rows.Scan(&n) == nil {
				kkAda[n] = true
			}
		}
		rows.Close()
		for _, no := range rc.UrutGrup {
			g := rc.Grup[no]
			if kkAda[no] {
				g[0].err("no_kk", "kk_terdaftar", no)
			}
			kepala := 0
			var wRef *pbaris
			for _, p := range g {
				if p.SHDK == domain.SHDKKepala {
					kepala++
					if kepala == 2 {
						p.err("hubungan_keluarga", "kk_kepala_ganda", no)
					}
				}
				if !p.W.kosong() {
					if wRef == nil {
						wRef = p
					} else if p.W != wRef.W {
						p.err("rt", "kk_beda_wilayah", no)
					}
				}
			}
			if kepala == 0 {
				g[0].err("hubungan_keluarga", "kk_tanpa_kepala", no)
			}
			if wRef == nil {
				g[0].err("rt", "kk_butuh_rt", no)
			}
		}
	}

	// wilayah wajib ada (atau akan dibuat)
	for _, p := range rc.Rows {
		if p.W.kosong() {
			continue
		}
		if _, ok := rc.rtID[p.W]; !ok && !o.BuatWilayah {
			p.err("rt", "wilayah_tak_ada", p.WAsli[0]+" / "+p.WAsli[1]+" / "+p.WAsli[2])
		}
	}

	// tandai baris yang dilewati: baris bermasalah + seluruh KK-nya (KK tidak boleh terpecah)
	for _, p := range rc.Rows {
		p.Skip = len(p.Errs) > 0
	}
	if o.Lewati {
		for _, no := range rc.UrutGrup {
			g := rc.Grup[no]
			bad := false
			for _, p := range g {
				bad = bad || p.Skip
			}
			if bad {
				for _, p := range g {
					if !p.Skip {
						p.Skip = true
						p.err("no_kk", "kk_dilewati", no)
					}
				}
			}
		}
	}
	for _, p := range rc.Rows {
		rc.Errs = append(rc.Errs, p.Errs...)
	}
	// hitung wilayah baru dari baris yang akan diimpor
	if o.BuatWilayah {
		sd, sr, st := map[string]bool{}, map[[2]string]bool{}, map[wilKey]bool{}
		for _, p := range rc.Rows {
			if p.Skip || p.W.kosong() {
				continue
			}
			if _, ok := rc.dusunID[p.W.d]; !ok && !sd[p.W.d] {
				sd[p.W.d] = true
				rc.WilayahBaru[0]++
			}
			if _, ok := rc.rwID[[2]string{p.W.d, p.W.r}]; !ok && !sr[[2]string{p.W.d, p.W.r}] {
				sr[[2]string{p.W.d, p.W.r}] = true
				rc.WilayahBaru[1]++
			}
			if _, ok := rc.rtID[p.W]; !ok && !st[p.W] {
				st[p.W] = true
				rc.WilayahBaru[2]++
			}
		}
	}
	return rc, nil
}

func (h *Handler) muatWilayah(ctx context.Context, rc *rencana) error {
	rows, err := h.DB.Query(ctx, "SELECT id, parent_id, level, nama FROM wilayah")
	if err != nil {
		return err
	}
	defer rows.Close()
	type w struct {
		id, level int
		parent    *int
		nama      string
	}
	var all []w
	byID := map[int]w{}
	for rows.Next() {
		var x w
		if err := rows.Scan(&x.id, &x.parent, &x.level, &x.nama); err != nil {
			return err
		}
		x.nama = normNama(x.nama)
		all = append(all, x)
		byID[x.id] = x
	}
	for _, x := range all {
		switch x.level {
		case 1:
			rc.dusunID[x.nama] = x.id
		case 2:
			if x.parent != nil {
				rc.rwID[[2]string{byID[*x.parent].nama, x.nama}] = x.id
			}
		case 3:
			if x.parent != nil {
				rw := byID[*x.parent]
				if rw.parent != nil {
					rc.rtID[wilKey{byID[*rw.parent].nama, rw.nama, x.nama}] = x.id
				}
			}
		}
	}
	return rows.Err()
}

func (rc *rencana) ringkas() (impor, lewati, kk int) {
	for _, p := range rc.Rows {
		if p.Skip {
			lewati++
		} else {
			impor++
		}
	}
	for _, no := range rc.UrutGrup {
		if !rc.Grup[no][0].Skip {
			kk++
		}
	}
	return
}

// ---------------------------------------------------------------- handler

func bacaUpload(w http.ResponseWriter, r *http.Request) (*tabel, opsiImpor, bool) {
	var o opsiImpor
	r.Body = http.MaxBytesReader(w, r.Body, imporMaxBytes+1<<20)
	if err := r.ParseMultipartForm(1 << 20); err != nil {
		if errors.Is(err, http.ErrNotMultipart) || errors.Is(err, http.ErrMissingBoundary) {
			httpx.Err(w, r, 400, "import_file_required")
		} else {
			httpx.Err(w, r, 413, "import_file_too_big")
		}
		return nil, o, false
	}
	f, hdr, err := r.FormFile("file")
	if err != nil {
		httpx.Err(w, r, 400, "import_file_required")
		return nil, o, false
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, imporMaxBytes+1))
	if err != nil || len(data) > imporMaxBytes {
		httpx.Err(w, r, 413, "import_file_too_big")
		return nil, o, false
	}
	o.NamaFile = potong(hdr.Filename, 200)
	o.Lewati = r.FormValue("lewati_error") == "1"
	o.BuatWilayah = r.FormValue("buat_wilayah") == "1"
	t, err := bacaTabel(hdr.Filename, data)
	var km errKolomWajib
	switch {
	case errors.As(err, &km):
		httpx.ErrP(w, r, 422, "import_missing_columns", map[string]string{"columns": strings.Join(km.Kolom, ", ")})
	case errors.Is(err, errTipeFile):
		httpx.Err(w, r, 422, "import_file_type")
	case errors.Is(err, errFileKosong):
		httpx.Err(w, r, 422, "import_file_empty")
	case errors.Is(err, errBanyakBaris):
		httpx.Err(w, r, 422, "import_too_many_rows")
	case err != nil:
		httpx.Err(w, r, 422, "import_file_type")
	default:
		return t, o, true
	}
	return nil, o, false
}

const maksError = 200

func (rc *rencana) ringkasanJSON(t *tabel, o opsiImpor) map[string]any {
	impor, lewati, kk := rc.ringkas()
	errs := rc.Errs
	if len(errs) > maksError {
		errs = errs[:maksError]
	}
	if errs == nil {
		errs = []ImporErr{}
	}
	contoh := []map[string]any{}
	for i, p := range rc.Rows {
		if i >= 8 {
			break
		}
		contoh = append(contoh, map[string]any{"baris": p.No, "data": p.Contoh, "ok": !p.Skip})
	}
	return map[string]any{
		"total": len(rc.Rows), "akan_diimpor": impor, "dilewati": lewati, "keluarga": kk,
		"wilayah_baru": rc.WilayahBaru, "ortu_luar_desa": rc.OrtuLuar, "masalah_total": len(rc.Errs), "masalah": errs, "contoh": contoh,
		"kolom_dikenal": t.Dikenal, "kolom_diabaikan": t.Diabaikan,
		"lewati_error": o.Lewati, "buat_wilayah": o.BuatWilayah,
	}
}

// ImporPratinjau: validasi berkas tanpa menyimpan apa pun.
func (h *Handler) ImporPratinjau(w http.ResponseWriter, r *http.Request) {
	t, o, ok := bacaUpload(w, r)
	if !ok {
		return
	}
	rc, err := h.analisis(r.Context(), t, o)
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	httpx.JSON(w, 200, rc.ringkasanJSON(t, o))
}

// Impor: validasi ulang (otoritatif) lalu simpan dalam satu transaksi. Mode ketat menolak seluruh berkas bila ada masalah.
func (h *Handler) Impor(w http.ResponseWriter, r *http.Request) {
	t, o, ok := bacaUpload(w, r)
	if !ok {
		return
	}
	rc, err := h.analisis(r.Context(), t, o)
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	n, lewati, _ := rc.ringkas()
	if !o.Lewati && len(rc.Errs) > 0 {
		out := rc.ringkasanJSON(t, o)
		out["code"], out["error"] = "import_has_errors", i18n.T(i18n.Lang(r), "import_has_errors", nil)
		httpx.JSON(w, 422, out)
		return
	}
	if n == 0 {
		httpx.Err(w, r, 422, "import_nothing")
		return
	}
	hasil, err := h.simpanImpor(r.Context(), rc, o, lewati)
	switch {
	case app.IsUnique(err):
		httpx.Err(w, r, 409, "import_conflict") // data berubah di antara pemeriksaan dan penyimpanan
	case err != nil:
		httpx.Err(w, r, 500, "internal_error")
	default:
		httpx.JSON(w, 201, hasil)
	}
}

type stmt struct {
	sql  string
	args []any
}

func kirim(ctx context.Context, tx pgx.Tx, ss []stmt) error {
	const potongan = 1500
	for i := 0; i < len(ss); i += potongan {
		j := min(i+potongan, len(ss))
		b := &pgx.Batch{}
		for _, s := range ss[i:j] {
			b.Queue(s.sql, s.args...)
		}
		br := tx.SendBatch(ctx, b)
		for range ss[i:j] {
			if _, err := br.Exec(); err != nil {
				br.Close()
				return err
			}
		}
		if err := br.Close(); err != nil {
			return err
		}
	}
	return nil
}

func (h *Handler) simpanImpor(ctx context.Context, rc *rencana, o opsiImpor, lewati int) (map[string]any, error) {
	uid := auth.From(ctx).UserID
	tx, err := h.DB.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var batch int64
	if err := tx.QueryRow(ctx, "INSERT INTO impor_batch(nama_file, dilewati, created_by) VALUES($1,$2,$3) RETURNING id", o.NamaFile, lewati, uid).Scan(&batch); err != nil {
		return nil, err
	}

	// wilayah baru (dusun -> RW -> RT), memakai ejaan pertama di berkas
	buat := func(parent *int, level int, nama string) (int, error) {
		var id int
		err := tx.QueryRow(ctx, "INSERT INTO wilayah(parent_id, level, nama, impor_id) VALUES($1,$2,$3,$4) RETURNING id", parent, level, nama, batch).Scan(&id)
		return id, err
	}
	nWil := 0
	for _, p := range rc.Rows {
		if p.Skip || p.W.kosong() {
			continue
		}
		if _, ok := rc.rtID[p.W]; ok {
			continue
		}
		d, ok := rc.dusunID[p.W.d]
		if !ok {
			if d, err = buat(nil, 1, p.WAsli[0]); err != nil {
				return nil, err
			}
			rc.dusunID[p.W.d] = d
			nWil++
		}
		rkey := [2]string{p.W.d, p.W.r}
		rw, ok := rc.rwID[rkey]
		if !ok {
			if rw, err = buat(&d, 2, p.WAsli[1]); err != nil {
				return nil, err
			}
			rc.rwID[rkey] = rw
			nWil++
		}
		rt, err := buat(&rw, 3, p.WAsli[2])
		if err != nil {
			return nil, err
		}
		rc.rtID[p.W] = rt
		nWil++
	}
	// wilayah KK = wilayah anggota yang terisi; anggota tanpa wilayah mengikuti KK
	wilKK := map[string]wilKey{}
	for _, no := range rc.UrutGrup {
		for _, p := range rc.Grup[no] {
			if !p.W.kosong() {
				wilKK[no] = p.W
				break
			}
		}
	}

	// id dialokasikan lebih dulu agar penduduk, detail, dan KK bisa dikirim dalam satu batch
	var aktif []*pbaris
	for _, p := range rc.Rows {
		if !p.Skip {
			aktif = append(aktif, p)
		}
	}
	ids, err := alokasiID(ctx, tx, "penduduk", len(aktif))
	if err != nil {
		return nil, err
	}
	var ss []stmt
	var kolIns, kolDet string
	var phIns, phDet string
	for i, p := range aktif {
		p.PendudukID = ids[i]
		cols := append(append([]string{}, p.B.coreCols...), "wilayah_id", "created_by", "impor_id", "id")
		var wid any
		w := p.W
		if w.kosong() && p.NoKK != "" {
			w = wilKK[p.NoKK]
		}
		if !w.kosong() {
			wid = rc.rtID[w]
		}
		vals := append(append([]any{}, p.B.coreVals...), wid, uid, batch, p.PendudukID)
		if err := p.B.encryptDetail(); err != nil { // menambah kolom *_idx, jadi harus sebelum daftar kolom dibentuk
			return nil, err
		}
		if kolIns == "" {
			kolIns = strings.Join(cols, ",")
			phIns = placeholders(1, len(cols))
			kolDet = strings.Join(append([]string{"penduduk_id"}, p.B.detCols...), ",")
			phDet = placeholders(1, len(p.B.detCols)+1)
		}
		ss = append(ss,
			stmt{"INSERT INTO penduduk(" + kolIns + ") VALUES(" + phIns + ")", vals},
			stmt{"INSERT INTO penduduk_detail(" + kolDet + ") VALUES(" + phDet + ")", append([]any{p.PendudukID}, p.B.detVals...)},
		)
	}
	if err := kirim(ctx, tx, ss); err != nil {
		return nil, err
	}

	// keluarga
	var grupAktif []string
	for _, no := range rc.UrutGrup {
		if !rc.Grup[no][0].Skip {
			grupAktif = append(grupAktif, no)
		}
	}
	kids, err := alokasiID(ctx, tx, "keluarga", len(grupAktif))
	if err != nil {
		return nil, err
	}
	ss = ss[:0]
	for i, no := range grupAktif {
		g := rc.Grup[no]
		var kepala *pbaris
		for _, p := range g {
			if p.SHDK == domain.SHDKKepala {
				kepala = p
			}
		}
		alamat, _ := kepala.In["alamat"].(string)
		var alamatV any
		if a := strings.TrimSpace(alamat); a != "" {
			alamatV = a
		}
		ss = append(ss, stmt{`INSERT INTO keluarga(id,no_kk,kepala_penduduk_id,wilayah_id,alamat,impor_id) VALUES($1,$2,$3,$4,$5,$6)`,
			[]any{kids[i], no, kepala.PendudukID, rc.rtID[wilKK[no]], alamatV, batch}})
		for _, p := range g {
			ss = append(ss, stmt{"UPDATE penduduk SET keluarga_id=$1, hubungan_keluarga=$2 WHERE id=$3", []any{kids[i], p.SHDK, p.PendudukID}})
			kode := domain.PKAnggotaMasuk
			if p == kepala {
				kode = domain.PKKeluargaBaru
			}
			ss = append(ss, stmt{`INSERT INTO log_keluarga(keluarga_id,kode_peristiwa,tgl_peristiwa,penduduk_id,detail,created_by)
				VALUES($1,$2,$6,$3,$4,$5)`, []any{kids[i], kode, p.PendudukID, map[string]any{"impor": batch, "no_kk": no}, uid, tenant.Today(ctx)}})
		}
	}
	if err := kirim(ctx, tx, ss); err != nil {
		return nil, err
	}

	hasil := map[string]any{"id": batch, "penduduk": len(aktif), "keluarga": len(grupAktif), "wilayah": nWil, "dilewati": lewati}
	if _, err := tx.Exec(ctx, "UPDATE impor_batch SET jumlah_penduduk=$2, jumlah_keluarga=$3, jumlah_wilayah=$4 WHERE id=$1", batch, len(aktif), len(grupAktif), nWil); err != nil {
		return nil, err
	}
	if err := app.Audit(ctx, tx, "impor", "impor", strconv.FormatInt(batch, 10), map[string]any{
		"nama_file": o.NamaFile, "penduduk": len(aktif), "keluarga": len(grupAktif), "wilayah": nWil, "dilewati": lewati,
	}); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return hasil, nil
}

func placeholders(from, n int) string {
	s := make([]string, n)
	for i := range s {
		s[i] = "$" + strconv.Itoa(from+i)
	}
	return strings.Join(s, ",")
}

// alokasiID mengambil n id dari sequence tabel (bigserial `<tabel>_id_seq`).
func alokasiID(ctx context.Context, tx pgx.Tx, tabel string, n int) ([]int64, error) {
	if n == 0 {
		return nil, nil
	}
	rows, err := tx.Query(ctx, "SELECT nextval(pg_get_serial_sequence($1,'id')) FROM generate_series(1,$2)", tabel, n)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]int64, 0, n)
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}
