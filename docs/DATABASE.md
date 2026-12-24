# Panduan Database (skala besar & perawatan)

PostgreSQL 16. Migrasi SQL berversi di `backend/migrations/NNNN_nama.sql`, dijalankan otomatis saat API start (tercatat di `schema_migrations`, satu transaksi per berkas).

## Prinsip desain
| Prinsip | Penerapan |
|---|---|
| Baris inti ramping | `penduduk` hanya kolom yang sering dibaca/difilter; sisanya 1:1 di `penduduk_detail`. Daftar/pencarian tidak menyentuh detail. |
| Penduduk tidak dihapus | Peristiwa mengubah `status_dasar` + menulis `log_penduduk`; jejak lengkap, tidak ada orphan. |
| Integritas di DB | FK nyata, `CHECK` (NIK/No.KK 16 digit, SHDK 1–11), indeks unik parsial `penduduk_kepala_uq` (tepat satu kepala per KK), `CHECK` keluarga_id ⇔ hubungan_keluarga. |
| Referensi = kode | Kolom referensi `smallint` berisi kode stabil; label per bahasa di aplikasi (i18n). Menambah opsi tidak butuh migrasi data. |
| Tabel log dipartisi | `log_penduduk`, `log_keluarga` (per `tgl_peristiwa`), `audit_log` (per `created_at`) — partisi `pre2020`, tahunan, dan `default`. |
| Pencarian cepat | `pg_trgm` GIN pada `nama` & `nik` (ILIKE '%…%'), indeks parsial `penduduk_hidup_nama_idx (nama,id) WHERE status_dasar='hidup'` untuk daftar default tanpa sort. |
| Tabel panas | `fillfactor=90` + autovacuum lebih agresif pada `penduduk` (HOT update, bloat rendah). |
| Terdokumentasi | `COMMENT ON TABLE/COLUMN` (lihat `\d+ penduduk`). |

## Konvensi
- Nama tabel/kolom `snake_case` bahasa Indonesia domain (penduduk, keluarga, wilayah), istilah teknis Inggris (`created_at`, `audit_log`).
- PK `bigint` (`bigserial`/sequence) untuk tabel yang bisa besar; `serial` hanya untuk tabel kecil (wilayah, modul, grup).
- Waktu: `timestamptz` untuk kejadian sistem, `date` untuk tanggal peristiwa/lahir.
- Migrasi **append-only**: jangan mengedit berkas yang sudah dirilis; buat nomor baru. Perubahan besar: salin → ubah → verifikasi (lihat 0004 sebagai contoh).
- Isian penduduk baru: kolom di `penduduk_detail` (kecuali dipakai filter/urut sering) + aturan di `internal/module/penduduk/spec.go` + `types.ts`/`fields.ts` + label i18n.

## Partisi
- Aplikasi memanggil `ensure_year_partitions()` saat start dan tiap 24 jam → partisi tahun berjalan s.d. +2 selalu ada (data di luar rentang masuk partisi `default`, tidak gagal).
- **Arsip/retensi**: `ALTER TABLE audit_log DETACH PARTITION audit_log_2021;` lalu dump/hapus. Tidak ada `DELETE` massal, tidak ada bloat.
- Kunci partisi harus ada di PK/unique (`(id, tgl_peristiwa)`); karena itu `log_keluarga.log_penduduk_id` adalah referensi lunak (tanpa FK). Selalu sertakan kolom tanggal saat mencari/menghapus satu baris agar partition pruning bekerja (contoh `MutasiBatal`).
- Bila `default` berisi baris tahun tertentu, partisi tahun itu tidak bisa dibuat: pindahkan baris dulu (`DETACH`/`INSERT`).

## Perawatan rutin
```sql
-- ukuran tabel & partisi
SELECT relname, pg_size_pretty(pg_total_relation_size(oid)) FROM pg_class WHERE relkind IN ('r','p') ORDER BY pg_total_relation_size(oid) DESC LIMIT 20;
-- indeks tak terpakai
SELECT relname, indexrelname, idx_scan FROM pg_stat_user_indexes WHERE idx_scan = 0 ORDER BY pg_relation_size(indexrelid) DESC;
-- bloat/vacuum
SELECT relname, n_dead_tup, last_autovacuum FROM pg_stat_user_tables ORDER BY n_dead_tup DESC LIMIT 10;
```
Cadangan: `pg_dump -Fc` terjadwal + WAL archiving untuk PITR pada produksi.

> Buku Bumindes (`/laporan/bumindes/*`) memuat data pribadi: tidak di-cache, dipaginasi (maks. 1000 baris) dengan OFFSET. Pada desa sangat besar, ganti ke keyset pagination seperti di bagian "Skala berikutnya". Belum diuji beban seperti laporan statistik di bawah.

## Hasil uji beban laporan
Desa uji dengan **300.000 penduduk**, 30.000 log, 1.120 wilayah (mesin dev, Docker): ringkasan 0,26 dtk, statistik kategori 0,10–0,26 dtk, piramida 0,16 dtk, rekap mutasi tahunan 0,20 dtk, per wilayah (1.120 baris) 0,11 dtk — semua tanpa cache; dari cache Redis ±5 ms. Agregasi memakai pemindaian paralel `penduduk` per desa (indeks berawalan `desa_id`); bila satu desa jauh lebih besar, rencana berikutnya: tabel rekap harian / materialized view (lihat "Skala berikutnya").

**Catatan operasional:** setelah *impor/pemuatan data massal* jalankan `VACUUM ANALYZE penduduk, penduduk_detail, log_penduduk;` — tanpa statistik, perencana bisa memilih rencana buruk (pada uji, sebuah INSERT 300 ribu baris tanpa `ANALYZE` > 10 menit vs ±10 detik sesudahnya).

## Multi-desa (multi-tenant)
Satu instalasi melayani banyak desa; data tiap desa terisolasi **berlapis**:
1. **Kolom `desa_id`** pada `wilayah`, `keluarga`, `penduduk`, `penduduk_detail`, `log_penduduk`, `log_keluarga`, `audit_log` (default `current_desa()`, jadi INSERT aplikasi tidak perlu menyebutnya). Keunikan per desa: `(desa_id, nik)`, `(desa_id, no_kk)`, `(desa_id, parent_id, level, nama)`. Orang yang pindah antar desa = catatan baru di desa tujuan (peristiwa *pindah masuk*) + *pindah keluar* di desa asal.
2. **FK komposit `(desa_id, id)`** — mustahil menautkan baris lintas desa (FK tidak tunduk pada RLS, jadi ini penjaga terakhir).
3. **Row Level Security** — policy `desa_id = current_desa()` (`FORCE`). `current_desa()` membaca setting `app.desa_id` yang diisi pool aplikasi setiap koneksi dipinjam (`platform.NewTenantPG`, dari context request). Tanpa desa terpilih tidak ada baris yang terlihat. Partisi anak: RLS aktif tanpa policy → akses langsung ke partisi ditolak.
4. **Aplikasi**: token membawa `did` (desa pengguna). Pengguna desa terkunci ke desanya (header `X-Desa-ID` diabaikan). Admin platform (`users.desa_id IS NULL`, grup *Super Admin*) memilih desa lewat `X-Desa-ID`; modul `desa` hanya untuk mereka. Rute data memakai `RequireDesa`.

**Dua role database** (agar RLS efektif — superuser selalu melewati RLS):
- `MIGRATE_DATABASE_URL` = pemilik skema (migrasi, pembuatan role/hak) — dipakai hanya saat start.
- `DATABASE_URL` = role runtime `era_app` (non-superuser, tanpa DDL, hanya DML). Dibuat/diselaraskan otomatis saat start (`platform.EnsureAppRole`); ganti password-nya di `DATABASE_URL` pada produksi. Aplikasi memperingatkan di log bila role runtime ternyata superuser/BYPASSRLS.
- Pembuatan partisi lewat fungsi `SECURITY DEFINER` `ensure_year_partitions` (role runtime tidak memiliki tabel).

Menambah tabel data desa baru: sertakan `desa_id int NOT NULL DEFAULT current_desa() REFERENCES desa(id)`, unik/indeks berawalan `desa_id`, FK komposit bila merujuk tabel desa lain, lalu `ENABLE`/`FORCE ROW LEVEL SECURITY` + policy `tenant_isolation` (salin dari migrasi 0005).

## Skala berikutnya (belum dikerjakan, keputusan saat dibutuhkan)
1. **`penduduk` puluhan juta baris**: partisi HASH pada `desa_id` (atau LIST per kelompok desa), daftar memakai keyset pagination (`WHERE (nama,id) > ($1,$2)`) menggantikan OFFSET, jumlah total perkiraan. Desa sangat besar bisa dipindah ke instalasi/shard sendiri (skema sudah per `desa_id`).
2. **Statistik/laporan berat**: materialized view / tabel rekap harian yang di-refresh terjadwal, bukan agregasi langsung pada tabel inti.
3. **Replika baca** untuk laporan; koneksi lewat PgBouncer (mode *session* — setting `app.desa_id` diset per peminjaman koneksi; pada mode *transaction* pindahkan ke `SET LOCAL` di dalam transaksi).
4. **Cadangan/pemulihan per desa**: ekspor terfilter `desa_id` (COPY … WHERE) atau pg_dump penuh + RLS saat restore.
5. Pengguna/grup per desa (saat ini grup & hak akses global; pengguna terikat satu desa).
