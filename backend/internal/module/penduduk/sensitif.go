package penduduk

import (
	"errors"
	"context"
	"net/http"
	"strconv"

	"github.com/erakependudukan/backend/internal/crypt"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// nik mengembalikan NIK hasil validasi (kolom inti "nik").
func (b *built) nik() string {
	for i, c := range b.coreCols {
		if c == "nik" {
			s, _ := b.coreVals[i].(string)
			return s
		}
	}
	return ""
}

// encryptDetail mengenkripsi kolom sensitif penduduk_detail dengan kunci milik NIK (nilai kosong tetap NULL).
func (b *built) encryptDetail() error {
	nik := b.nik()
	n := len(b.detCols)
	for i := 0; i < n; i++ {
		c := b.detCols[i]
		s, ok := b.detVals[i].(string)
		if (c == "nik_ayah" || c == "nik_ibu") && !crypt.IsEncrypted(s) { // blind index untuk silsilah (dari NIK orang tua polos; kosong -> NULL)
			var idx any
			if h := crypt.BlindIndex(s); h != "" {
				idx = h
			}
			b.detCols, b.detVals = append(b.detCols, c+"_idx"), append(b.detVals, idx)
		}
		if !ok || !crypt.IsSensitive(c) {
			continue
		}
		enc, err := crypt.EncryptField(nik, s)
		if err != nil {
			return err
		}
		b.detVals[i] = enc
	}
	return nil
}

// rekeyKTP mengenkripsi ulang berkas KTP saat NIK berubah.
func rekeyKTP(r *http.Request, tx pgx.Tx, id int64, oldNIK, newNIK string) error {
	rows, err := tx.Query(r.Context(), "SELECT sisi, data FROM penduduk_ktp WHERE penduduk_id=$1", id)
	if err != nil {
		return err
	}
	type item struct {
		sisi string
		data []byte
	}
	var items []item
	for rows.Next() {
		var it item
		if err := rows.Scan(&it.sisi, &it.data); err != nil {
			rows.Close()
			return err
		}
		items = append(items, it)
	}
	rows.Close()
	for _, it := range items {
		plain, err := crypt.Open(oldNIK, it.data, ktpAAD(id, it.sisi))
		if err != nil {
			return err
		}
		sealed, err := crypt.Seal(newNIK, plain, ktpAAD(id, it.sisi))
		if err != nil {
			return err
		}
		if _, err := tx.Exec(r.Context(), "UPDATE penduduk_ktp SET data=$1, updated_at=now() WHERE penduduk_id=$2 AND sisi=$3", sealed, id, it.sisi); err != nil {
			return err
		}
	}
	return nil
}

// EncryptLegacy mengenkripsi nilai sensitif lama yang masih berupa teks biasa (dijalankan saat start,
// memakai koneksi pemilik skema yang tidak terikat RLS). Aman dijalankan berulang.
func EncryptLegacy(ctx context.Context, db *pgxpool.Pool) (int, error) {
	sel := "SELECT d.penduduk_id, p.nik"
	for _, c := range crypt.Sensitive {
		sel += ", coalesce(d." + c + ",'')"
	}
	rows, err := db.Query(ctx, sel+" FROM penduduk_detail d JOIN penduduk p ON p.id=d.penduduk_id")
	if err != nil {
		return 0, err
	}
	type upd struct {
		id   int64
		cols []string
		vals []any
	}
	var todo []upd
	for rows.Next() {
		var id int64
		var nik string
		vals := make([]string, len(crypt.Sensitive))
		dest := []any{&id, &nik}
		for i := range vals {
			dest = append(dest, &vals[i])
		}
		if err := rows.Scan(dest...); err != nil {
			rows.Close()
			return 0, err
		}
		u := upd{id: id}
		for i, c := range crypt.Sensitive {
			if vals[i] == "" || crypt.IsEncrypted(vals[i]) {
				continue
			}
			enc, err := crypt.EncryptField(nik, vals[i])
			if err != nil {
				rows.Close()
				return 0, err
			}
			u.cols, u.vals = append(u.cols, c), append(u.vals, enc)
		}
		if len(u.cols) > 0 {
			todo = append(todo, u)
		}
	}
	rows.Close()
	for _, u := range todo {
		set, args := "", []any{u.id}
		for i, c := range u.cols {
			if i > 0 {
				set += ","
			}
			args = append(args, u.vals[i])
			set += c + "=$" + strconv.Itoa(len(args))
		}
		if _, err := db.Exec(ctx, "UPDATE penduduk_detail SET "+set+" WHERE penduduk_id=$1", args...); err != nil {
			return 0, err
		}
	}
	return len(todo), nil
}

// BackfillParentIndex mengisi blind index NIK ayah/ibu untuk baris lama (dijalankan saat start dengan koneksi
// pemilik skema). Aman dijalankan berulang: hanya baris yang indeksnya masih kosong.
func BackfillParentIndex(ctx context.Context, db *pgxpool.Pool) (int, error) {
	rows, err := db.Query(ctx, `SELECT d.penduduk_id, p.nik, coalesce(d.nik_ayah,''), coalesce(d.nik_ibu,'')
		FROM penduduk_detail d JOIN penduduk p ON p.id=d.penduduk_id
		WHERE (d.nik_ayah IS NOT NULL AND d.nik_ayah <> '' AND d.nik_ayah_idx IS NULL)
		   OR (d.nik_ibu  IS NOT NULL AND d.nik_ibu  <> '' AND d.nik_ibu_idx  IS NULL)`)
	if err != nil {
		return 0, err
	}
	type upd struct {
		id        int64
		ayah, ibu any
	}
	var todo []upd
	for rows.Next() {
		var id int64
		var nik, ayah, ibu string
		if err := rows.Scan(&id, &nik, &ayah, &ibu); err != nil {
			rows.Close()
			return 0, err
		}
		u := upd{id: id}
		if h := crypt.BlindIndex(crypt.DecryptField(nik, ayah)); h != "" {
			u.ayah = h
		}
		if h := crypt.BlindIndex(crypt.DecryptField(nik, ibu)); h != "" {
			u.ibu = h
		}
		todo = append(todo, u)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return 0, err
	}
	for _, u := range todo {
		if _, err := db.Exec(ctx, "UPDATE penduduk_detail SET nik_ayah_idx=$2, nik_ibu_idx=$3 WHERE penduduk_id=$1", u.id, u.ayah, u.ibu); err != nil {
			return 0, err
		}
	}
	return len(todo), nil
}

// ikutiNIKOrangTua memperbarui nik_ayah/nik_ibu (dan blind index-nya) semua anak saat NIK orang tua berubah.
// Anak ditemukan lewat blind index NIK lama; nilai dienkripsi ulang dengan kunci NIK masing-masing anak.
func ikutiNIKOrangTua(ctx context.Context, tx pgx.Tx, oldNIK, newNIK string) ([]int64, error) {
	idx := crypt.BlindIndex(oldNIK)
	if idx == "" || oldNIK == newNIK {
		return nil, nil
	}
	rows, err := tx.Query(ctx, `SELECT d.penduduk_id, p.nik, coalesce(d.nik_ayah,''), coalesce(d.nik_ibu,'')
		FROM penduduk_detail d JOIN penduduk p ON p.id=d.penduduk_id WHERE d.nik_ayah_idx=$1 OR d.nik_ibu_idx=$1`, idx)
	if err != nil {
		return nil, err
	}
	type upd struct {
		id                 int64
		ayah, ibu, ai, ii any
	}
	var todo []upd
	for rows.Next() {
		var id int64
		var nik, ayah, ibu string
		if err := rows.Scan(&id, &nik, &ayah, &ibu); err != nil {
			rows.Close()
			return nil, err
		}
		u := upd{id: id}
		ganti := func(stored string) (any, any, error) {
			if crypt.DecryptField(nik, stored) != oldNIK {
				return nil, nil, nil // kolom ini bukan milik orang tua tsb: biarkan (nil = tak berubah, ditangani di bawah)
			}
			enc, err := crypt.EncryptField(nik, newNIK)
			return enc, crypt.BlindIndex(newNIK), err
		}
		var e1, e2 error
		u.ayah, u.ai, e1 = ganti(ayah)
		u.ibu, u.ii, e2 = ganti(ibu)
		if e1 != nil || e2 != nil {
			rows.Close()
			return nil, errors.Join(e1, e2)
		}
		todo = append(todo, u)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	ids := make([]int64, 0, len(todo))
	for _, u := range todo {
		ids = append(ids, u.id)
		if _, err := tx.Exec(ctx, `UPDATE penduduk_detail SET
			nik_ayah=coalesce($2, nik_ayah), nik_ayah_idx=coalesce($3, nik_ayah_idx),
			nik_ibu=coalesce($4, nik_ibu),   nik_ibu_idx=coalesce($5, nik_ibu_idx) WHERE penduduk_id=$1`,
			u.id, u.ayah, u.ai, u.ibu, u.ii); err != nil {
			return nil, err
		}
	}
	return ids, nil
}
