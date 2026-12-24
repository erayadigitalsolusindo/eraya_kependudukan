// Package silsilah menyusun pohon keluarga (leluhur, keturunan, saudara, pasangan) dari relasi NIK:
// leluhur lewat nik_ayah/nik_ibu (terenkripsi; dibuka dengan kunci NIK anak), keturunan lewat blind index
// penduduk_detail.nik_ayah_idx / nik_ibu_idx (lihat migrasi 0021).
package silsilah

import (
	"context"
	"errors"
	"net/http"
	"strconv"

	"github.com/erakependudukan/backend/internal/app"
	"github.com/erakependudukan/backend/internal/crypt"
	"github.com/erakependudukan/backend/internal/httpx"
	"github.com/jackc/pgx/v5"
)

const (
	maxNodes = 400 // batas pengaman per permintaan
	maxNaik  = 6
	maxTurun = 6
	defNaik  = 3
	defTurun = 3

	selectCol = `p.id, p.nik, p.nama, p.jenis_kelamin::text, p.tanggal_lahir::text, p.status_dasar::text, k.no_kk, p.hubungan_keluarga,
		coalesce(d.nik_ayah,''), coalesce(d.nik_ibu,''), coalesce(d.nama_ayah,''), coalesce(d.nama_ibu,''),
		EXISTS(SELECT 1 FROM penduduk_foto f WHERE f.penduduk_id=p.id)
		FROM penduduk p LEFT JOIN keluarga k ON k.id=p.keluarga_id LEFT JOIN penduduk_detail d ON d.penduduk_id=p.id`
)

// Orang: satu simpul pohon. Terdaftar=false berarti orang tua hanya dikenal dari nama/NIK di isian anak.
type Orang struct {
	ID        int64   `json:"id,omitempty"`
	NIK       string  `json:"nik,omitempty"`
	Nama      string  `json:"nama"`
	JK        string  `json:"jk,omitempty"`
	TglLahir  string  `json:"tanggal_lahir,omitempty"`
	Status    string  `json:"status_dasar,omitempty"`
	NoKK      *string `json:"no_kk,omitempty"`
	Terdaftar bool    `json:"terdaftar"`
	AdaFoto   bool    `json:"ada_foto,omitempty"`

	Ayah     *Orang   `json:"ayah,omitempty"`
	Ibu      *Orang   `json:"ibu,omitempty"`
	Pasangan []Orang  `json:"pasangan,omitempty"`
	Anak     []*Orang `json:"anak,omitempty"`

	hubungan          *int16
	nikAyah, nikIbu   string
	namaAyah, namaIbu string
}

type Hasil struct {
	Orang     *Orang  `json:"orang"`
	Saudara   []Orang `json:"saudara"`
	Terpotong bool    `json:"terpotong"`
}

type builder struct {
	ctx   context.Context
	h     *Handler
	nodes int
	visit map[int64]bool
	cut   bool
}

func scan(row pgx.Row) (*Orang, error) {
	o := &Orang{Terdaftar: true}
	err := row.Scan(&o.ID, &o.NIK, &o.Nama, &o.JK, &o.TglLahir, &o.Status, &o.NoKK, &o.hubungan,
		&o.nikAyah, &o.nikIbu, &o.namaAyah, &o.namaIbu, &o.AdaFoto)
	if err != nil {
		return nil, err
	}
	o.nikAyah, o.nikIbu = crypt.DecryptField(o.NIK, o.nikAyah), crypt.DecryptField(o.NIK, o.nikIbu)
	return o, nil
}

func (b *builder) byNIK(nik string) (*Orang, error) {
	if nik == "" {
		return nil, nil
	}
	o, err := scan(b.h.DB.QueryRow(b.ctx, "SELECT "+selectCol+" WHERE p.nik=$1", nik))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return o, err
}

// anakDari: penduduk yang NIK ayah/ibunya = nik (lewat blind index).
func (b *builder) anakDari(nik string) ([]*Orang, error) {
	idx := crypt.BlindIndex(nik)
	if idx == "" {
		return nil, nil
	}
	rows, err := b.h.DB.Query(b.ctx, "SELECT "+selectCol+" WHERE d.nik_ayah_idx=$1 OR d.nik_ibu_idx=$1 ORDER BY p.tanggal_lahir, p.id", idx)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*Orang
	for rows.Next() {
		o, err := scan(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, o)
	}
	return out, rows.Err()
}

// orangTua: simpul ayah/ibu. Bila tidak terdaftar tetapi ada nama/NIK, tetap tampil sebagai simpul "tidak terdaftar".
func (b *builder) orangTua(nik, nama string) (*Orang, error) {
	p, err := b.byNIK(nik)
	if err != nil || p != nil || (nik == "" && nama == "") {
		return p, err
	}
	n := nama
	if n == "" {
		n = nik
	}
	return &Orang{Nama: n, NIK: nik}, nil
}

// naik mengisi Ayah/Ibu secara rekursif sampai `depth` tingkat.
func (b *builder) naik(o *Orang, depth int) error {
	if depth <= 0 || !o.Terdaftar {
		return nil
	}
	ayah, err := b.orangTua(o.nikAyah, o.namaAyah)
	if err != nil {
		return err
	}
	ibu, err := b.orangTua(o.nikIbu, o.namaIbu)
	if err != nil {
		return err
	}
	for _, p := range []**Orang{&ayah, &ibu} {
		if *p == nil {
			continue
		}
		if b.nodes >= maxNodes || ((*p).Terdaftar && b.visit[(*p).ID]) {
			b.cut = true
			*p = nil
			continue
		}
		b.nodes++
		if (*p).Terdaftar {
			b.visit[(*p).ID] = true
		}
		if err := b.naik(*p, depth-1); err != nil {
			return err
		}
	}
	o.Ayah, o.Ibu = ayah, ibu
	return nil
}

// turun mengisi Anak (dan Pasangan) secara rekursif sampai `depth` tingkat.
func (b *builder) turun(o *Orang, depth int) error {
	if depth <= 0 || !o.Terdaftar {
		return nil
	}
	kids, err := b.anakDari(o.NIK)
	if err != nil {
		return err
	}
	pasangan := map[int64]bool{}
	for _, k := range kids {
		if b.nodes >= maxNodes || b.visit[k.ID] {
			b.cut = true
			continue
		}
		b.nodes++
		b.visit[k.ID] = true
		other := k.nikAyah // pasangan = orang tua lain dari anak ini
		if o.NIK == k.nikAyah {
			other = k.nikIbu
		}
		if other != "" && other != o.NIK {
			p, err := b.byNIK(other)
			if err != nil {
				return err
			}
			if p != nil && !pasangan[p.ID] {
				pasangan[p.ID] = true
				o.Pasangan = append(o.Pasangan, *p)
			}
		}
		if err := b.turun(k, depth-1); err != nil {
			return err
		}
		o.Anak = append(o.Anak, k)
	}
	return nil
}

// pasanganKK: pasangan menurut KK (kepala <-> istri) bila belum ada pasangan dari anak bersama.
func (b *builder) pasanganKK(o *Orang) error {
	if len(o.Pasangan) > 0 || o.hubungan == nil || o.NoKK == nil {
		return nil
	}
	var want int16
	switch *o.hubungan {
	case 1:
		want = 2 // kepala -> istri
	case 2:
		want = 1 // istri -> kepala
	default:
		return nil
	}
	rows, err := b.h.DB.Query(b.ctx, "SELECT "+selectCol+" WHERE k.no_kk=$1 AND p.hubungan_keluarga=$2 AND p.id<>$3 AND p.status_dasar='hidup' ORDER BY p.id", *o.NoKK, want, o.ID)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		p, err := scan(rows)
		if err != nil {
			return err
		}
		o.Pasangan = append(o.Pasangan, *p)
	}
	return rows.Err()
}

func intParam(r *http.Request, name string, def, max int) int {
	n, err := strconv.Atoi(r.URL.Query().Get(name))
	if err != nil || n < 0 {
		return def
	}
	if n > max {
		return max
	}
	return n
}

// Get: pohon keluarga seorang penduduk. ?naik=N (tingkat leluhur) &turun=N (tingkat keturunan).
func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	id, ok := app.IDParam(r, "id")
	if !ok {
		httpx.Err(w, r, 400, "invalid_id")
		return
	}
	b := &builder{ctx: r.Context(), h: h, visit: map[int64]bool{id: true}, nodes: 1}
	root, err := scan(h.DB.QueryRow(r.Context(), "SELECT "+selectCol+" WHERE p.id=$1", id))
	if errors.Is(err, pgx.ErrNoRows) {
		httpx.Err(w, r, 404, "penduduk_not_found")
		return
	}
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	if err = b.naik(root, intParam(r, "naik", defNaik, maxNaik)); err == nil {
		err = b.turun(root, intParam(r, "turun", defTurun, maxTurun))
	}
	if err == nil {
		err = b.pasanganKK(root)
	}
	saudara := []Orang{} // anak lain dari ayah/ibu yang sama
	if err == nil {
		seen := map[int64]bool{id: true}
		for _, par := range []*Orang{root.Ayah, root.Ibu} {
			if par == nil || !par.Terdaftar {
				continue
			}
			var kids []*Orang
			if kids, err = b.anakDari(par.NIK); err != nil {
				break
			}
			for _, k := range kids {
				if !seen[k.ID] {
					seen[k.ID] = true
					saudara = append(saudara, *k)
				}
			}
		}
	}
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	httpx.JSON(w, 200, Hasil{Orang: root, Saudara: saudara, Terpotong: b.cut})
}
