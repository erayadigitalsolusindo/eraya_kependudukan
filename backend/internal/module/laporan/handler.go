package laporan

import (
	"context"
	"github.com/erakependudukan/backend/internal/tenant"
	"net/http"
	"strconv"
	"time"

	"github.com/erakependudukan/backend/internal/domain"
)

// SexCount: jumlah per jenis kelamin.
type SexCount struct {
	L int64 `json:"L"`
	P int64 `json:"P"`
}

func (s *SexCount) add(sex string, n int64) {
	if sex == "L" {
		s.L += n
	} else {
		s.P += n
	}
}

func (s SexCount) Total() int64 { return s.L + s.P }

// aliveBySex: penduduk berstatus hidup per jenis kelamin.
func (h *Handler) aliveBySex(ctx context.Context) (SexCount, error) {
	var c SexCount
	rows, err := h.DB.Query(ctx, "SELECT jenis_kelamin::text, count(*) FROM penduduk WHERE status_dasar='hidup' GROUP BY 1")
	if err != nil {
		return c, err
	}
	defer rows.Close()
	for rows.Next() {
		var sex string
		var n int64
		if err := rows.Scan(&sex, &n); err != nil {
			return c, err
		}
		c.add(sex, n)
	}
	return c, rows.Err()
}

// eventsBetween: jumlah peristiwa penduduk per kode & jenis kelamin pada [from, to).
func (h *Handler) eventsBetween(ctx context.Context, from, to time.Time) (map[int]*SexCount, error) {
	rows, err := h.DB.Query(ctx, `SELECT l.kode_peristiwa, p.jenis_kelamin::text, count(*) FROM log_penduduk l JOIN penduduk p ON p.id=l.penduduk_id
		WHERE l.tgl_peristiwa >= $1 AND l.tgl_peristiwa < $2 GROUP BY 1,2`, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[int]*SexCount{}
	for rows.Next() {
		var kode int
		var sex string
		var n int64
		if err := rows.Scan(&kode, &sex, &n); err != nil {
			return nil, err
		}
		if out[kode] == nil {
			out[kode] = &SexCount{}
		}
		out[kode].add(sex, n)
	}
	return out, rows.Err()
}

func ev(m map[int]*SexCount, kode int) SexCount {
	if c := m[kode]; c != nil {
		return *c
	}
	return SexCount{}
}

// ---------------------------------------------------------------- ringkasan

func (h *Handler) Ringkasan(w http.ResponseWriter, r *http.Request) {
	h.respond(w, r, "ringkasan", "", func() (any, error) {
		ctx := r.Context()
		alive, err := h.aliveBySex(ctx)
		if err != nil {
			return nil, err
		}
		var kk, tanpaKK int64
		if err := h.DB.QueryRow(ctx, `SELECT count(DISTINCT keluarga_id), count(*) FILTER (WHERE keluarga_id IS NULL)
			FROM penduduk WHERE status_dasar='hidup'`).Scan(&kk, &tanpaKK); err != nil {
			return nil, err
		}
		now := tenant.Now(ctx)
		y := now.Year()
		events, err := h.eventsBetween(ctx, time.Date(y, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(y+1, 1, 1, 0, 0, 0, 0, time.UTC))
		if err != nil {
			return nil, err
		}
		return map[string]any{
			"penduduk": alive, "keluarga": kk, "tanpa_keluarga": tanpaKK, "tahun": y,
			"lahir": ev(events, domain.PLahir), "mati": ev(events, domain.PMati), "masuk": ev(events, domain.PPindahMasuk),
			"keluar": ev(events, domain.PPindahKeluar),
		}, nil
	})
}

// ---------------------------------------------------------------- statistik per kategori

// kategori: kolom referensi yang bisa direkap. `join` untuk kolom pada penduduk_detail.
var kategori = map[string]struct{ expr, join, ref string }{
	"agama":          {"p.agama", "", "agama"},
	"warga_negara":   {"p.warga_negara", "", "warga_negara"},
	"pendidikan":     {"p.pendidikan", "", "pendidikan"},
	"pekerjaan":      {"p.pekerjaan", "", "pekerjaan"},
	"status_kawin":   {"p.status_kawin", "", "status_kawin"},
	"golongan_darah": {"d.golongan_darah", "LEFT JOIN penduduk_detail d ON d.penduduk_id=p.id", "golongan_darah"},
	"cacat":          {"d.cacat", "LEFT JOIN penduduk_detail d ON d.penduduk_id=p.id", "cacat"},
	"sakit_menahun":  {"d.sakit_menahun", "LEFT JOIN penduduk_detail d ON d.penduduk_id=p.id", "sakit_menahun"},
}

type kodeRow struct {
	Kode int    `json:"kode"`           // 0 = belum diisi
	Nama string `json:"nama,omitempty"` // hanya pekerjaan tambahan desa (kode >= 100)
	SexCount
	Jumlah int64 `json:"jumlah"`
}

// Statistik: jumlah penduduk hidup per kode kategori & jenis kelamin (kode tanpa data tetap ditampilkan = 0).
func (h *Handler) Statistik(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("kategori")
	k, ok := kategori[name]
	if !ok {
		h.respond(w, r, "statistik-invalid", name, func() (any, error) { return nil, codeError("bad_request") })
		return
	}
	h.respond(w, r, "statistik", name, func() (any, error) {
		rows, err := h.DB.Query(r.Context(), "SELECT coalesce("+k.expr+",0), p.jenis_kelamin::text, count(*) FROM penduduk p "+k.join+
			" WHERE p.status_dasar='hidup' GROUP BY 1,2")
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		by := map[int]*SexCount{}
		for rows.Next() {
			var kode int
			var sex string
			var n int64
			if err := rows.Scan(&kode, &sex, &n); err != nil {
				return nil, err
			}
			if by[kode] == nil {
				by[kode] = &SexCount{}
			}
			by[kode].add(sex, n)
		}
		if err := rows.Err(); err != nil {
			return nil, err
		}
		out := []kodeRow{}
		aktif := map[int]bool{}
		for _, code := range domain.RefCodes(k.ref) {
			aktif[code] = true
		}
		for _, code := range domain.AllRefCodes(k.ref) {
			if !aktif[code] && by[code] == nil { // pilihan nonaktif hanya ditampilkan bila masih dipakai data
				continue
			}
			row := kodeRow{Kode: code}
			if c := by[code]; c != nil {
				row.SexCount = *c
			}
			row.Jumlah = row.Total()
			out = append(out, row)
		}
		if k.ref == "pekerjaan" { // pekerjaan tambahan desa yang sudah disetujui
			kr, err := h.DB.Query(r.Context(), "SELECT kode, nama FROM pekerjaan_kustom WHERE status='disetujui' ORDER BY nama")
			if err != nil {
				return nil, err
			}
			defer kr.Close()
			for kr.Next() {
				row := kodeRow{}
				if err := kr.Scan(&row.Kode, &row.Nama); err != nil {
					return nil, err
				}
				if c := by[row.Kode]; c != nil {
					row.SexCount = *c
				}
				row.Jumlah = row.Total()
				out = append(out, row)
			}
		}
		if c := by[0]; c != nil { // belum diisi
			out = append(out, kodeRow{Kode: 0, SexCount: *c, Jumlah: c.Total()})
		}
		return map[string]any{"kategori": name, "ref": k.ref, "baris": out}, nil
	})
}

// ---------------------------------------------------------------- piramida penduduk

const pyramidGroups = 16 // 0-4, 5-9, ..., 70-74, 75+

// Piramida: penduduk hidup per kelompok umur 5 tahunan & jenis kelamin; opsional dibatasi satu wilayah (beserta turunannya).
func (h *Handler) Piramida(w http.ResponseWriter, r *http.Request) {
	wid, _ := strconv.Atoi(r.URL.Query().Get("wilayah_id"))
	h.respond(w, r, "piramida", strconv.Itoa(wid), func() (any, error) {
		q := `SELECT LEAST(date_part('year', age(current_date, p.tanggal_lahir))::int / 5, 15), p.jenis_kelamin::text, count(*)
			FROM penduduk p WHERE p.status_dasar='hidup'`
		args := []any{}
		if wid > 0 {
			q += ` AND p.wilayah_id IN (WITH RECURSIVE s AS (SELECT id FROM wilayah WHERE id=$1
				UNION ALL SELECT w.id FROM wilayah w JOIN s ON w.parent_id=s.id) SELECT id FROM s)`
			args = append(args, wid)
		}
		rows, err := h.DB.Query(r.Context(), q+" GROUP BY 1,2", args...)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		groups := make([]SexCount, pyramidGroups)
		for rows.Next() {
			var g int
			var sex string
			var n int64
			if err := rows.Scan(&g, &sex, &n); err != nil {
				return nil, err
			}
			if g < 0 {
				g = 0
			}
			groups[g].add(sex, n)
		}
		return map[string]any{"wilayah_id": wid, "kelompok": groups}, rows.Err()
	})
}

// ---------------------------------------------------------------- rekap mutasi bulanan

type bulanRow struct {
	Bulan    int                 `json:"bulan"`
	Awal     SexCount            `json:"awal"`
	Kejadian map[string]SexCount `json:"kejadian"` // kunci = kode peristiwa
	Akhir    SexCount            `json:"akhir"`
}

// delta: kontribusi peristiwa terhadap jumlah penduduk hidup (+ lahir/masuk, − mati/pindah/hilang/pergi).
func delta(kode int) int64 {
	switch kode {
	case domain.PLahir, domain.PPindahMasuk:
		return 1
	case domain.PMati, domain.PPindahKeluar, domain.PHilang, domain.PPergi:
		return -1
	}
	return 0
}

// Mutasi: rekap peristiwa per bulan untuk satu tahun, beserta jumlah penduduk awal & akhir bulan.
// Awal/akhir direkonstruksi mundur dari jumlah hidup saat ini dengan membalik peristiwa yang terjadi setelahnya.
func (h *Handler) Mutasi(w http.ResponseWriter, r *http.Request) {
	tahun, err := strconv.Atoi(r.URL.Query().Get("tahun"))
	if err != nil {
		tahun = tenant.Now(r.Context()).Year()
	}
	h.respond(w, r, "mutasi", strconv.Itoa(tahun), func() (any, error) {
		if tahun < 2000 || tahun > 2100 {
			return nil, codeError("bad_request")
		}
		ctx := r.Context()
		from, to := time.Date(tahun, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(tahun+1, 1, 1, 0, 0, 0, 0, time.UTC)
		rows, err := h.DB.Query(ctx, `SELECT date_part('month', l.tgl_peristiwa)::int, l.kode_peristiwa, p.jenis_kelamin::text, count(*)
			FROM log_penduduk l JOIN penduduk p ON p.id=l.penduduk_id WHERE l.tgl_peristiwa >= $1 AND l.tgl_peristiwa < $2 GROUP BY 1,2,3`, from, to)
		if err != nil {
			return nil, err
		}
		months := make([]bulanRow, 12)
		net := make([]SexCount, 12)
		for i := range months {
			months[i] = bulanRow{Bulan: i + 1, Kejadian: map[string]SexCount{}}
		}
		for rows.Next() {
			var m, kode int
			var sex string
			var n int64
			if err := rows.Scan(&m, &kode, &sex, &n); err != nil {
				rows.Close()
				return nil, err
			}
			c := months[m-1].Kejadian[strconv.Itoa(kode)]
			c.add(sex, n)
			months[m-1].Kejadian[strconv.Itoa(kode)] = c
			if sex == "L" {
				net[m-1].L += n * delta(kode)
			} else {
				net[m-1].P += n * delta(kode)
			}
		}
		rows.Close()

		alive, err := h.aliveBySex(ctx)
		if err != nil {
			return nil, err
		}
		after, err := h.netAfter(ctx, to)
		if err != nil {
			return nil, err
		}
		// akhir Desember = sekarang − perubahan setelah tahun ini
		cur := SexCount{L: alive.L - after.L, P: alive.P - after.P}
		for m := 11; m >= 0; m-- {
			months[m].Akhir = cur
			cur = SexCount{L: cur.L - net[m].L, P: cur.P - net[m].P}
			months[m].Awal = cur
		}
		return map[string]any{"tahun": tahun, "bulan": months, "sekarang": alive}, nil
	})
}

// netAfter: perubahan bersih penduduk hidup akibat peristiwa pada/ setelah `t`.
func (h *Handler) netAfter(ctx context.Context, t time.Time) (SexCount, error) {
	var c SexCount
	rows, err := h.DB.Query(ctx, `SELECT l.kode_peristiwa, p.jenis_kelamin::text, count(*) FROM log_penduduk l JOIN penduduk p ON p.id=l.penduduk_id
		WHERE l.tgl_peristiwa >= $1 GROUP BY 1,2`, t)
	if err != nil {
		return c, err
	}
	defer rows.Close()
	for rows.Next() {
		var kode int
		var sex string
		var n int64
		if err := rows.Scan(&kode, &sex, &n); err != nil {
			return c, err
		}
		if sex == "L" {
			c.L += n * delta(kode)
		} else {
			c.P += n * delta(kode)
		}
	}
	return c, rows.Err()
}

// ---------------------------------------------------------------- statistik per wilayah

type wilayahRow struct {
	ID       int      `json:"id"`
	ParentID *int     `json:"parent_id"`
	Level    int      `json:"level"`
	Nama     string   `json:"nama"`
	Penduduk SexCount `json:"penduduk"`
	Jumlah   int64    `json:"jumlah"`
	Keluarga int64    `json:"keluarga"`
}

// Wilayah: penduduk hidup (per jenis kelamin) dan jumlah keluarga per dusun/RW/RT, dijumlahkan ke atas; plus yang belum punya wilayah.
func (h *Handler) Wilayah(w http.ResponseWriter, r *http.Request) {
	h.respond(w, r, "wilayah", "", func() (any, error) {
		ctx := r.Context()
		rows, err := h.DB.Query(ctx, "SELECT id, parent_id, level, nama FROM wilayah ORDER BY level, urut, nama")
		if err != nil {
			return nil, err
		}
		list := []*wilayahRow{}
		byID := map[int]*wilayahRow{}
		for rows.Next() {
			x := &wilayahRow{}
			if err := rows.Scan(&x.ID, &x.ParentID, &x.Level, &x.Nama); err != nil {
				rows.Close()
				return nil, err
			}
			list, byID[x.ID] = append(list, x), x
		}
		rows.Close()

		// langsung per wilayah (umumnya RT), lalu dijumlahkan ke leluhur
		direct := map[int]*SexCount{}
		kk := map[int]int64{}
		var none SexCount
		var noneKK int64
		pr, err := h.DB.Query(ctx, "SELECT wilayah_id, jenis_kelamin::text, count(*) FROM penduduk WHERE status_dasar='hidup' GROUP BY 1,2")
		if err != nil {
			return nil, err
		}
		type agg struct {
			wid *int
			sex string
			n   int64
		}
		var aggs []agg
		for pr.Next() {
			var a agg
			if err := pr.Scan(&a.wid, &a.sex, &a.n); err != nil {
				pr.Close()
				return nil, err
			}
			aggs = append(aggs, a)
		}
		pr.Close()
		for _, a := range aggs {
			if a.wid == nil {
				none.add(a.sex, a.n)
				continue
			}
			if direct[*a.wid] == nil {
				direct[*a.wid] = &SexCount{}
			}
			direct[*a.wid].add(a.sex, a.n)
		}
		// keluarga dihitung terpisah agar satu KK tidak terhitung ganda (L dan P)
		kr, err := h.DB.Query(ctx, "SELECT wilayah_id, count(DISTINCT keluarga_id) FROM penduduk WHERE status_dasar='hidup' AND keluarga_id IS NOT NULL GROUP BY 1")
		if err != nil {
			return nil, err
		}
		for kr.Next() {
			var wid *int
			var n int64
			if err := kr.Scan(&wid, &n); err != nil {
				kr.Close()
				return nil, err
			}
			if wid == nil {
				noneKK += n
			} else {
				kk[*wid] += n
			}
		}
		kr.Close()
		for id, c := range direct {
			for cur := byID[id]; cur != nil; {
				cur.Penduduk.L += c.L
				cur.Penduduk.P += c.P
				if cur.ParentID == nil {
					break
				}
				cur = byID[*cur.ParentID]
			}
		}
		for id, n := range kk {
			for cur := byID[id]; cur != nil; {
				cur.Keluarga += n
				if cur.ParentID == nil {
					break
				}
				cur = byID[*cur.ParentID]
			}
		}
		for _, x := range list {
			x.Jumlah = x.Penduduk.Total()
		}
		return map[string]any{"wilayah": list, "tanpa_wilayah": map[string]any{"penduduk": none, "jumlah": none.Total(), "keluarga": noneKK}}, nil
	})
}
