# Analisis Arsitektur OpenSID (referensi: `refrensi/OpenSID-umum`)

## 1. Gambaran umum
OpenSID = Sistem Informasi Desa. PHP 8.1, **hibrida CodeIgniter 3 + komponen Laravel 10** (Eloquent, Blade, Validation, Queue, Cache, dll.).
Kode lama (CI3) hidup berdampingan dengan kode baru (Eloquent/Blade) → banyak duplikasi dan "TODO" — jangan ditiru, cukup diambil **konsep & alurnya**.

| Lapisan | Lokasi | Catatan |
|---|---|---|
| Controller (CI3) | `donjo-app/controllers/*` (~170) | satu controller per fitur, nama snake_case |
| Model lama | `donjo-app/models/*_model.php` | logika bisnis inti (Penduduk, Keluarga, Wilayah) |
| Model baru (Eloquent) | `app/Models/*` (172) | relasi, scope, accessor |
| Enum | `app/Enums/*` (~70) | semua referensi statis (agama, pekerjaan, SHDK, status dasar, dst.) |
| View admin | `resources/views/admin/*` (Blade) + `donjo-app/views` (lama) | tema AdminLTE |
| Portal warga | `resources/views/layanan_mandiri` | login NIK+PIN |
| Web publik | `resources/views/web` + `storage/app/themes` | tema bisa ditukar |
| Modul opsional | `Modules/{Analisis,Anjungan,BukuTamu,Kehadiran,Lapak,Pelanggan}` | struktur mirip nwidart/laravel-modules (`module.json`, Routes, Models, Views) |
| Migrasi | `donjo-app/models/migrations/Migrasi_YYYYMM*` + `struktur_tabel/` | satu migrasi per bulan, ~250 tabel |
| Rute | `donjo-app/Routes/Web/{admin,frontend,mandiri,install}.php`, `api.php` | |

## 2. Konsep multi-desa
Hampir setiap tabel punya `config_id` (trait `ConfigId` memfilter otomatis) → satu DB bisa memuat banyak desa. Tabel `config` = identitas desa (kode desa/kecamatan/kabupaten/provinsi, logo, peta).

## 3. Domain inti kependudukan (yang paling relevan untuk "erakependudukan")

**Hierarki wilayah** – `tweb_wil_clusterdesa`: satu tabel untuk Dusun → RW → RT (kolom `dusun`,`rw`,`rt`; baris dengan rt=0 = RW, rw=0 = dusun). `id_kepala` menunjuk penduduk. Punya data peta (lat/lng/path polygon).
> Saran: di aplikasi baru pakai tabel `wilayah` hierarkis (`parent_id`, `level`) — lebih bersih.

**Penduduk** – `tweb_penduduk` (±80 kolom): identitas (nik, nama, sex, tempat/tgl lahir), `id_kk` + `kk_level` (SHDK / hubungan dalam keluarga), `id_rtm` + `rtm_level` (rumah tangga), `id_cluster` (wilayah), agama, pendidikan (KK & sedang ditempuh), pekerjaan, status kawin, WNI/WNA, ayah/ibu, golongan darah, cacat, sakit menahun, KB, hamil, asuransi, akta, KTP-el (`ktp_el`, `status_rekam`), data kelahiran, kontak, **`status_dasar`** (1 hidup, 2 mati, 3 pindah, 4 hilang, 6 pergi, 9 tidak valid) dan **`status`** (1 tetap, 2 tidak tetap/sementara).
View `penduduk_hidup` & `keluarga_aktif` = filter siap pakai (status_dasar = hidup).

**Keluarga** – `tweb_keluarga`: `no_kk`, `nik_kepala`, `id_cluster`, `alamat`, `kelas_sosial`, `tgl_cetak_kk`. Anggota = penduduk dengan `id_kk` sama; kepala = `kk_level = 1`.
**Rumah Tangga** – `tweb_rtm` (+ `rtm_level`) untuk data sosial ekonomi/bantuan.

**Pola "event sourcing ringan" (INTI KONSEP):** perubahan status tidak menghapus data, tapi menulis log peristiwa:
- `log_penduduk` – (id_pend, `kode_peristiwa`, tgl_peristiwa, tgl_lapor, catatan, data kematian [tempat, jam, sebab, penolong, akta], data pindah [ref_pindah, alamat_tujuan], no_kk/nama_kk saat itu). Kode: 1 Lahir, 2 Mati, 3 Pindah keluar, 4 Hilang, 5 Pindah masuk, 6 Tidak tetap pergi.
- `log_keluarga` – peristiwa keluarga (keluarga baru, kepala meninggal/pindah, anggota masuk/keluar, kepala berganti).
- `log_perubahan_penduduk`, `log_hapus_penduduk` – audit perubahan/hapus.
- Laporan bulanan (Buku Induk, Mutasi, Rekapitulasi, KTP&KK – "Bumindes") dihitung dari log ini.

**Alur utama (dari `Penduduk_model` / `Keluarga_model`):**
1. Tambah penduduk (lahir / pindah masuk / data awal) → validasi NIK (16 digit, unik; NIK sementara jika belum ada) → insert + `log_penduduk`.
2. Buat KK dari seorang penduduk → set `kk_level=1`, status tetap, insert `tweb_keluarga`, `log_keluarga(KELUARGA_BARU)`.
3. Tambah/pindah anggota, ubah SHDK, pindah wilayah KK (ikut memindahkan semua anggota).
4. Ubah status dasar (mati/pindah/hilang) → update `status_dasar` + tulis `log_penduduk` (+ `log_keluarga` bila kepala keluarga). Ada "kembalikan status" (undo).
5. Statistik/DPT/laporan = query atas view penduduk hidup + filter wilayah, umur, sex, dll.

## 4. Layanan surat (fitur kedua terbesar)
- `tweb_surat_format` – template surat (HTML) + `kode_isian` (placeholder) + `form_isian` + `syarat_surat`, orientasi/ukuran/margin, penomoran (`format_nomor`), flag QR/TTE/mandiri, masa berlaku. `template` bawaan vs `template_desa` (override per desa).
- `log_surat` – arsip surat: snapshot isi (`isi_surat`), pamong penandatangan (nama disalin agar tidak berubah), `status` (0 konsep, 1 cetak), verifikasi bertingkat (operator → sekdes → kades), TTE, soft-delete.
- `permohonan_surat` – permohonan dari warga lewat portal mandiri (status, syarat, no antrian).
- Alur: pilih jenis surat → pilih penduduk (ajax/select2) → isi form → pratinjau → simpan konsep → verifikasi → cetak PDF (+ nomor otomatis, QR).
- Surat dinas, surat masuk/keluar, disposisi, klasifikasi surat = modul terpisah.

## 5. Autentikasi & hak akses
- `user` (admin/operator, terhubung ke `tweb_desa_pamong`), `user_grup`, `grup_akses` (grup × modul → level akses 0/1/2/3 = tidak/baca/ubah/hapus).
- `setting_modul` = **menu sidebar sekaligus daftar permission** (±140 baris: slug, url, ikon, parent, urut, aktif). Seed di `app/database/seeders/DataAwal/SettingModul.php`.
- Login: captcha, throttle (`login_attempts`), OTP/2FA (email/telegram), reset password.
- Warga: `tweb_penduduk_mandiri` (NIK + PIN, ganti PIN pertama, verifikasi email/telegram).

## 6. Modul fungsional lain (peta fitur)
Pemerintahan desa (identitas, pamong/perangkat, jabatan), Kelompok/Lembaga, Suplemen & Program Bantuan (peserta per penduduk/keluarga/RTM), DTKS, Pemilihan (DPT), Statistik kependudukan (rentang umur, pendidikan, pekerjaan, dst. – statis & dinamis), Analisis (kuesioner/indikator), Pembangunan, Keuangan (APBDes), Inventaris & Tanah/Cdesa/Persil, GIS (point/garis/area/polygon), Web CMS (artikel, menu, widget, galeri, slider, komentar, teks berjalan), Pengaduan, Pesan/Mailbox/SMS/Telegram/FCM, Buku Tamu, Kehadiran perangkat, Anjungan (kiosk), Lapak, Sinkronisasi OpenDK, Backup/Restore DB.

## 7. Pelajaran desain (ambil / perbaiki)
**Diambil:** log peristiwa kependudukan; status dasar terpisah dari status tetap/sementara; NIK sementara; wilayah dusun/RW/RT; template surat berbasis placeholder + arsip snapshot; menu = permission; portal warga terpisah; multi-tenant `config_id` (opsional).
**Diperbaiki di versi baru:** tabel referensi dipisah (agama, pekerjaan, … → tabel/enum konsisten, bukan 2 sistem); satu tabel `penduduk` yang terlalu lebar → pecah (`penduduk`, `penduduk_kontak`, `penduduk_kelahiran`, `penduduk_dokumen`); `status` & `status_dasar` pakai enum/tipe jelas; `nik_kepala` di keluarga sebaiknya FK `kepala_penduduk_id`; foreign key + constraint nyata (OpenSID banyak yang longgar); migrasi tunggal berversi (bukan per bulan); API-first.

## 8. Usulan stack baru (Go + Svelte + Redis + PostgreSQL + AdminLTE)
```
erakependudukan/
├─ backend/                  # Go
│  ├─ cmd/api/main.go
│  ├─ internal/
│  │  ├─ config/  auth/  middleware/ (rbac, ratelimit, audit)
│  │  ├─ wilayah/ penduduk/ keluarga/ mutasi/ (handler, service, repo per domain)
│  │  ├─ surat/ (template engine → PDF)   laporan/  user/
│  │  └─ platform/ (postgres, redis, storage, mailer)
│  ├─ migrations/ (golang-migrate / goose)
│  └─ queries/ (sqlc)       # atau GORM
├─ frontend/                 # SvelteKit (SPA/adapter-static) + AdminLTE 3/4 (CSS, bootstrap)
│  └─ src/routes/(admin)/{penduduk,keluarga,mutasi,surat,laporan,pengaturan}
├─ deploy/ (docker-compose: postgres, redis, api, nginx)
└─ docs/
```
- **Go**: Chi/Echo/Fiber + sqlc/pgx (atau GORM), JWT access + refresh (refresh/sesi di Redis), RBAC mengikuti pola `modul × level`.
- **Redis**: sesi/refresh token, rate-limit login, cache statistik & referensi, antrian job (asynq) untuk cetak PDF/export/impor.
- **PostgreSQL**: FK ketat, `CHECK`, index parsial NIK, view/materialized view untuk statistik, `audit_log` (jsonb) menggantikan banyak tabel log.
- **Svelte + AdminLTE**: pakai CSS AdminLTE (layout sidebar/navbar/card/DataTable-style) dengan komponen Svelte (DataTable server-side, form, select, modal); jangan pakai jQuery plugin-nya.
- PDF surat: template HTML → chromedp / wkhtmltopdf / gotenberg.

## 9. Urutan pengerjaan yang disarankan
1. Fondasi: auth, user/grup/modul-permission, identitas desa, wilayah.
2. Penduduk + Keluarga + log peristiwa (lahir, mati, pindah, masuk, hilang) – inti.
3. Statistik & laporan bulanan (buku induk/mutasi).
4. Surat (template, nomor, arsip, PDF) + portal warga.
5. Fitur tambahan sesuai konsep baru.

> Lisensi: OpenSID GPL-3.0. Menyalin kode/skema mentah akan mewajibkan turunannya GPL-3; mengambil konsep/alur dan menulis ulang sendiri tidak.
