package laporan

// Laporan bantuan: rekap per program, penyaluran per bulan, sebaran per wilayah, dan pemerataan (berapa warga menerima 0/1/2/3+ program).
// Semua angka agregat tanpa NIK/nama, jadi cukup hak baca modul `laporan` dan hasilnya boleh di-cache.
// Data sumber: bantuan_program & bantuan_penerima (modul Bantuan); penerima berstatus `batal` tidak dihitung sebagai penerima.

import (
	"net/http"
	"strconv"

	"github.com/erakependudukan/backend/internal/tenant"
)

type bantuanProgramRow struct {
	ID       int64  `json:"id"`
	Nama     string `json:"nama"`
	Sumber   string `json:"sumber"`
	Jenis    string `json:"jenis"`
	Sasaran  string `json:"sasaran"`
	Nilai    int64  `json:"nilai"`
	Kuota    int64  `json:"kuota"` // 0 = tanpa batas
	Mulai    string `json:"mulai"`
	Selesai  string `json:"selesai"`
	Aktif    bool   `json:"aktif"`
	Penerima int64  `json:"penerima"` // terdaftar + diterima
	Diterima int64  `json:"diterima"`
	Batal    int64  `json:"batal"`
	Tersalur int64  `json:"tersalur"` // total jumlah yang sudah diterima
}

type bantuanBulanRow struct {
	Bulan    int   `json:"bulan"`
	Diterima int64 `json:"diterima"`
	Tersalur int64 `json:"tersalur"`
}

type bantuanWilayahRow struct {
	ID       int    `json:"id"`
	ParentID *int   `json:"parent_id"`
	Level    int    `json:"level"`
	Nama     string `json:"nama"`
	Penerima int64  `json:"penerima"`
	Diterima int64  `json:"diterima"`
	Tersalur int64  `json:"tersalur"`
}

// Bantuan: rekap bantuan. Parameter opsional: `tahun` (penyaluran per bulan, default tahun berjalan) dan
// `program_id` (membatasi penyaluran per bulan & per wilayah ke satu program).
func (h *Handler) Bantuan(w http.ResponseWriter, r *http.Request) {
	tahun, err := strconv.Atoi(r.URL.Query().Get("tahun"))
	if err != nil {
		tahun = tenant.Now(r.Context()).Year()
	}
	pid, _ := strconv.ParseInt(r.URL.Query().Get("program_id"), 10, 64)
	h.respond(w, r, "bantuan", strconv.Itoa(tahun)+":"+strconv.FormatInt(pid, 10), func() (any, error) {
		if tahun < 2000 || tahun > 2100 || pid < 0 {
			return nil, codeError("bad_request")
		}
		ctx := r.Context()

		// ---- rekap per program
		rows, err := h.DB.Query(ctx, `SELECT p.id, p.nama, p.sumber, p.jenis, p.sasaran, p.nilai, coalesce(p.kuota,0), p.mulai::text, coalesce(p.selesai::text,''), p.aktif,
			count(b.id) FILTER (WHERE b.status<>'batal'), count(b.id) FILTER (WHERE b.status='diterima'), count(b.id) FILTER (WHERE b.status='batal'),
			coalesce(sum(b.jumlah) FILTER (WHERE b.status='diterima'),0)
			FROM bantuan_program p LEFT JOIN bantuan_penerima b ON b.program_id=p.id
			GROUP BY p.id ORDER BY p.aktif DESC, p.mulai DESC, p.id DESC`)
		if err != nil {
			return nil, err
		}
		programs := []bantuanProgramRow{}
		var sum struct {
			Program, Aktif, Penerima, Diterima, Batal, Tersalur int64
		}
		for rows.Next() {
			x := bantuanProgramRow{}
			if err := rows.Scan(&x.ID, &x.Nama, &x.Sumber, &x.Jenis, &x.Sasaran, &x.Nilai, &x.Kuota, &x.Mulai, &x.Selesai, &x.Aktif,
				&x.Penerima, &x.Diterima, &x.Batal, &x.Tersalur); err != nil {
				rows.Close()
				return nil, err
			}
			programs = append(programs, x)
			sum.Program++
			if x.Aktif {
				sum.Aktif++
			}
			sum.Penerima += x.Penerima
			sum.Diterima += x.Diterima
			sum.Batal += x.Batal
			sum.Tersalur += x.Tersalur
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return nil, err
		}

		// ---- penyaluran per bulan pada `tahun`
		bulan := make([]bantuanBulanRow, 12)
		for i := range bulan {
			bulan[i].Bulan = i + 1
		}
		mr, err := h.DB.Query(ctx, `SELECT date_part('month', tanggal_terima)::int, count(*), coalesce(sum(jumlah),0) FROM bantuan_penerima
			WHERE status='diterima' AND date_part('year', tanggal_terima)::int=$1 AND ($2=0 OR program_id=$2) GROUP BY 1`, tahun, pid)
		if err != nil {
			return nil, err
		}
		for mr.Next() {
			var m int
			var n, jml int64
			if err := mr.Scan(&m, &n, &jml); err != nil {
				mr.Close()
				return nil, err
			}
			bulan[m-1].Diterima, bulan[m-1].Tersalur = n, jml
		}
		mr.Close()
		if err := mr.Err(); err != nil {
			return nil, err
		}

		// ---- per wilayah (penduduk → wilayahnya; keluarga → wilayah KK), dijumlahkan ke atas seperti laporan Per Wilayah
		wr, err := h.DB.Query(ctx, "SELECT id, parent_id, level, nama FROM wilayah ORDER BY level, urut, nama")
		if err != nil {
			return nil, err
		}
		wilayah := []*bantuanWilayahRow{}
		byID := map[int]*bantuanWilayahRow{}
		for wr.Next() {
			x := &bantuanWilayahRow{}
			if err := wr.Scan(&x.ID, &x.ParentID, &x.Level, &x.Nama); err != nil {
				wr.Close()
				return nil, err
			}
			wilayah, byID[x.ID] = append(wilayah, x), x
		}
		wr.Close()
		if err := wr.Err(); err != nil {
			return nil, err
		}
		ar, err := h.DB.Query(ctx, `SELECT coalesce(pd.wilayah_id, kk.wilayah_id), count(*) FILTER (WHERE b.status<>'batal'), count(*) FILTER (WHERE b.status='diterima'),
			coalesce(sum(b.jumlah) FILTER (WHERE b.status='diterima'),0)
			FROM bantuan_penerima b LEFT JOIN penduduk pd ON pd.id=b.penduduk_id LEFT JOIN keluarga kk ON kk.id=b.keluarga_id
			WHERE ($1=0 OR b.program_id=$1) GROUP BY 1`, pid)
		if err != nil {
			return nil, err
		}
		type agg struct {
			wid           *int
			n, terima, jm int64
		}
		var aggs []agg
		for ar.Next() {
			var a agg
			if err := ar.Scan(&a.wid, &a.n, &a.terima, &a.jm); err != nil {
				ar.Close()
				return nil, err
			}
			aggs = append(aggs, a)
		}
		ar.Close()
		if err := ar.Err(); err != nil {
			return nil, err
		}
		var tanpa bantuanWilayahRow
		for _, a := range aggs {
			if a.wid == nil || byID[*a.wid] == nil {
				tanpa.Penerima += a.n
				tanpa.Diterima += a.terima
				tanpa.Tersalur += a.jm
				continue
			}
			for cur := byID[*a.wid]; cur != nil; {
				cur.Penerima += a.n
				cur.Diterima += a.terima
				cur.Tersalur += a.jm
				if cur.ParentID == nil {
					break
				}
				cur = byID[*cur.ParentID]
			}
		}

		// ---- pemerataan: penduduk hidup menurut jumlah program berbeda yang sudah diterimanya (langsung atau lewat KK)
		sr, err := h.DB.Query(ctx, `WITH r AS (SELECT program_id, penduduk_id, keluarga_id FROM bantuan_penerima WHERE status='diterima'),
			rec AS (
				SELECT program_id, penduduk_id AS pid FROM r WHERE penduduk_id IS NOT NULL
				UNION
				SELECT r.program_id, p.id FROM r JOIN penduduk p ON p.keluarga_id=r.keluarga_id AND p.status_dasar='hidup' WHERE r.keluarga_id IS NOT NULL
			), c AS (SELECT pid, count(*) AS n FROM rec GROUP BY pid)
			SELECT LEAST(coalesce(c.n,0),3)::int, count(*) FROM penduduk p LEFT JOIN c ON c.pid=p.id WHERE p.status_dasar='hidup' GROUP BY 1`)
		if err != nil {
			return nil, err
		}
		sebaran := make([]int64, 4) // indeks = jumlah program (3 = tiga atau lebih)
		for sr.Next() {
			var k int
			var n int64
			if err := sr.Scan(&k, &n); err != nil {
				sr.Close()
				return nil, err
			}
			sebaran[k] = n
		}
		sr.Close()
		if err := sr.Err(); err != nil {
			return nil, err
		}

		return map[string]any{
			"tahun": tahun, "program_id": pid,
			"ringkasan": map[string]int64{"program": sum.Program, "program_aktif": sum.Aktif, "penerima": sum.Penerima,
				"diterima": sum.Diterima, "batal": sum.Batal, "tersalur": sum.Tersalur},
			"program":       programs,
			"bulan":         bulan,
			"wilayah":       wilayah,
			"tanpa_wilayah": tanpa,
			"sebaran":       sebaran,
		}, nil
	})
}
