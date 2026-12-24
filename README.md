# EraKependudukan

Sistem informasi kependudukan desa/kelurahan. Konsep dan alur mengacu pada OpenSID (lihat [ANALISIS_OPENSID.md](ANALISIS_OPENSID.md)).

**Stack:** Go (chi, pgx) · PostgreSQL 16 · Redis 7 · SvelteKit (SPA) + **TypeScript** + Tailwind CSS (tampilan mengacu AdminLTE) · **multi-bahasa (id/en)**.

## Menjalankan (dev)
```bash
cp .env.example .env
docker compose up -d postgres redis      # Postgres :5433, Redis :6380 di host
cd backend && go run ./cmd/api           # API :8080, migrasi + admin awal otomatis
cd frontend && npm install --ignore-scripts && node node_modules/esbuild/install.js && npm run dev   # :5173
```
Login awal: **admin platform** (Super Admin) `ADMIN_USERNAME` / `ADMIN_PASSWORD` (default `admin` / `admin123`) — ganti di produksi. Admin platform membuat desa + administrator desa di menu **Desa**, lalu memilih desa lewat pemilih di navbar. Pengguna desa hanya melihat desanya.
Dua koneksi DB: `MIGRATE_DATABASE_URL` (pemilik skema, hanya saat start) dan `DATABASE_URL` (role runtime non-superuser `era_app`, dibuat otomatis) agar isolasi antar desa (RLS) efektif.
Semua sekaligus di Docker: `docker compose --profile full up --build`.
Cek tipe frontend: `npm run check` · cek backend: `go vet ./...` · uji backend: `cd backend && go test ./...`.

### Uji otomatis
`internal/integration` berisi uji integrasi (keluarga, audit/riwayat, mutasi, aturan Data Perlu Diperbaiki, buku administrasi/Bumindes) terhadap **PostgreSQL + Redis dev yang sedang menyala** (`docker compose up -d postgres redis`). Satu database sementara `era_it_*` dibuat per proses (migrasi penuh + role runtime non-superuser, jadi RLS aktif seperti produksi) dan dihapus sesudahnya; Redis memakai db 9. Tiap tes memakai desa & pengguna sendiri. Bila Postgres/Redis tidak menyala, tes integrasi **dilewati** (bukan gagal) dan log menyebut alasannya. Uji tanpa database: `internal/app` (diff audit), `internal/module/laporan` (rekonstruksi rekap akhir bulan, penyusun filter SQL), `internal/module/kualitas` (kelengkapan aturan & label kamus). Menambah aturan kualitas data → tambahkan kasus di `integration/kualitas_test.go`.

## Struktur
```
backend/
  cmd/api/main.go            # perakitan: config, DB, Redis, daftar modul, router
  migrations/                # SQL berversi (di-embed, dijalankan saat start)
  internal/
    app/                     # Deps bersama (DB, Auth), interface Module, middleware hak akses Need()
    domain/                  # konstanta domain lintas modul (SHDK, kode peristiwa)
    httpx/  i18n/            # respons JSON + error berkode & terlokalisasi (Accept-Language)
    auth/  config/  platform/
    module/<fitur>/          # satu folder per fitur: handler.go (logika HTTP+SQL) + routes.go (Register)
      identity  desa  pengguna  wilayah  penduduk  keluarga  rumahtangga  mutasi  surat  laporan (statistik + bumindes)
      kas  aduan  audit  kualitas
frontend/src/
  lib/                       # lintas fitur: api/client.ts, i18n/{id,en}.ts, stores, components, utils
  features/<fitur>/          # types.ts + api.ts per fitur (tipe & pemanggil API)
  routes/                    # halaman tipis: login, (app)/ layout + halaman per fitur
```

### Menambah modul baru (mis. `surat`)
1. **DB**: tambah `backend/migrations/000N_surat.sql` dan satu baris `modul` (slug) + `grup_akses`.
2. **Backend**: buat `internal/module/surat/{handler.go,routes.go}`; di `routes.go` `Register(r)` memakai `h.Need("surat", level)`. Tambahkan `surat.New(deps)` ke daftar `modules` di `cmd/api/main.go`.
3. **Pesan error**: tambah kode di `internal/i18n/id.go` dan `en.go`; pakai `httpx.Err(w, r, status, "kode")`.
4. **Frontend**: buat `src/features/surat/{types.ts,api.ts}`, halaman `src/routes/(app)/surat/+page.svelte`, dan kunci teks di `lib/i18n/id.ts` (bahasa lain wajib melengkapi — compiler memeriksanya).

### Multi-bahasa
- **Frontend**: `$t('kunci', { param })` di komponen, `tr('kunci')` di kode non-reaktif. Kamus `lib/i18n/id.ts` (sumber, menentukan tipe `MessageKey`) dan `en.ts` (`Record<MessageKey,string>` → kunci yang kurang = error compile). Bahasa disimpan di localStorage, default dari bahasa browser; pemilih ada di navbar/login. Bahasa baru: buat kamus + daftarkan di `lib/i18n/index.ts`.
- **Backend**: klien mengirim `Accept-Language`; error berbentuk `{"code","error","params"}` dengan `error` sudah diterjemahkan (`internal/i18n`). Label menu dibuat di frontend dari slug modul (`menu.<slug>`).
- Data referensi (SHDK, jenis peristiwa) disimpan sebagai kode angka/string stabil; labelnya di kamus, jadi tidak terkunci ke satu bahasa.

## Database (skala besar & perawatan)
Detail lengkap di [docs/DATABASE.md](docs/DATABASE.md): penduduk dipecah inti/detail, tabel log dipartisi per tahun (dijaga otomatis oleh aplikasi), indeks trigram untuk pencarian, constraint integritas di DB (mis. satu kepala per KK), panduan arsip partisi & langkah skala berikutnya.

### Isian penduduk (data-driven)
Aturan validasi di `backend/internal/module/penduduk/spec.go`, daftar kode referensi di `backend/internal/domain/referensi.go` (`GET /referensi`), form di frontend dibangun dari `features/penduduk/fields.ts`, label dari kamus (`penduduk.f.*`, `ref.<kelompok>.<kode>`).

## Laporan & statistik
Menu **Laporan** (per desa, hak akses modul `laporan`): **Statistik** (ringkasan + rekap per agama/pendidikan/pekerjaan/status kawin/kewarganegaraan/golongan darah/cacat/sakit menahun, dipisah L/P), **Mutasi Bulanan** (peristiwa per bulan + jumlah awal/akhir), **Piramida Penduduk** (kelompok umur 5 tahunan, opsional per wilayah), **Per Wilayah** (dusun › RW › RT, dijumlahkan ke atas). Semua tabel bisa diunduh CSV; grafik berupa SVG tanpa pustaka.
- Angka dihitung langsung dari `penduduk` (hidup) dan `log_penduduk`; **jumlah awal/akhir bulan direkonstruksi mundur** dari jumlah hidup saat ini dengan membalik peristiwa sesudahnya (konsisten dengan fitur batalkan peristiwa). Dijamin oleh uji: akhir = awal + (lahir+masuk) − (mati+keluar+hilang+pergi), dan awal bulan berikutnya = akhir bulan sebelumnya.
- Hasil di-cache di Redis ±60 detik per desa+parameter (`app.Cache`); tombol **Perbarui** memakai `?fresh=1`.
- Menambah kategori statistik: satu baris di `kategori` (`internal/module/laporan/handler.go`) + label `laporan.cat.<nama>`.

### Buku Administrasi Desa (Bumindes)
Tab **Buku Administrasi** di menu Laporan (`/laporan/bumindes`), mengikuti Permendagri 12/2015 Lampiran A: **Buku Induk Penduduk** (filter status/wilayah/cari), **Buku Mutasi** (peristiwa per rentang tanggal + ringkasan WNI/WNA × L/P), **Rekapitulasi Akhir Bulan** (awal, lahir, datang, mati, pindah, akhir per WNI/WNA × L/P; direkonstruksi mundur seperti rekap mutasi) serta **Buku KTP** (penduduk wajib KTP ≥ 17 tahun atau pernah kawin, status KTP-el, berkas KTP) dan **Buku KK** (KK beranggota hidup, tanggal cetak KK). Semua bisa **dicetak** (kop desa dari Identitas Desa, kertas A4 lanskap, kontrol disembunyikan, blok tanda tangan sekretaris & kepala desa dari menu Perangkat Desa — dipilih dari jabatan yang memuat "kepala desa/kades/lurah" dan "sekretaris/sekdes") dan diunduh **CSV** (semua halaman, bukan hanya yang tampil).
- Endpoint `GET /laporan/bumindes/{induk,mutasi,rekap,sementara,ktp,kk}` (kode: `internal/module/laporan/bumindes.go`). Memuat NIK & nama, sehingga butuh hak baca **laporan dan penduduk** dan **tidak di-cache** di Redis (berbeda dengan statistik).
- Halaman berukuran maks. 1000 baris. **Buku Penduduk Sementara** (A.4): penduduk berstatus tinggal sementara, dengan asal & maksud (dari log pindah masuk), tanggal datang dan pergi.

## Layanan surat
Menu **Surat** (per desa): **Arsip**, **Template**, **Perangkat Desa** (penandatangan), **Identitas Desa** (kop surat).
- **Template**: HTML dengan placeholder `{{kode}}` (penduduk, surat, desa, penandatangan + isian tambahan buatan sendiri), ukuran kertas/orientasi/margin, format nomor (`{urut:3}/{kode}/{desa}/{bulan_romawi}/{tahun}`), bahasa surat (id/en). Template bawaan bisa diedit langsung: perubahan disimpan sebagai *versi desa* (`surat_template.bawaan_id`, migrasi 0026) yang menggantikan bawaan di desa itu saja, dan tombol **Kembalikan ke bawaan** menghapus versi desa (konsep surat dialihkan kembali; surat terbit tetap karena snapshot). Template bawaan aslinya tidak pernah berubah; "Salin" tetap ada untuk menduplikasi. HTML disanitasi di server (tanpa script/iframe/event/url); isi tiap nilai di-escape.
- **Alur**: konsep → terbitkan (nomor diberikan **atomik** per desa/tahun via tabel counter; snapshot isi final disimpan) → batalkan (nomor tidak dipakai ulang). Surat terbit tidak dapat diubah.
- **Cetak/PDF**: `Cetak` memakai dokumen ber-`@page` sesuai template (cetak/Simpan sebagai PDF dari browser). PDF server lewat **Gotenberg** bila `GOTENBERG_URL` diisi (`docker compose --profile pdf up -d gotenberg`, lalu `GOTENBERG_URL=http://localhost:3010`).
- Arsip `surat_arsip` dipartisi per tahun + RLS per desa. Menambah kode isian bawaan: `internal/module/surat/render.go` (`kodeGroups`) + `data.go` (`buildValues`) + label di kamus (`surat.kode.*`).
- Akun uji lokal: [docs/AKUN_DEV.md](docs/AKUN_DEV.md).

## Kas & Iuran
Menu **Kas & Iuran** (modul `kas`): pencatatan sederhana **uang masuk / uang keluar** tanpa debit-kredit. Saldo = masuk − keluar (transaksi sah). **Buku Kas** (form satu layar, rekap bulanan, per kategori, CSV), **Tagihan Iuran** (buat tagihan bulanan untuk semua KK aktif — idempoten — lalu klik *Sudah Bayar*; uang masuk tercatat otomatis), **Jenis Iuran** (nama + nominal/bulan). Transaksi tidak dihapus, hanya **dibatalkan dengan alasan**; membatalkan pembayaran iuran mengembalikan tagihan ke "belum". Tabel: `kas_transaksi`, `iuran_jenis`, `iuran_tagihan` (migrasi 0014).

## Bantuan
Menu **Bantuan** (modul `bantuan`, migrasi 0025): **program bantuan** (nama, sumber pusat/provinsi/kabupaten/desa/swasta, jenis uang/barang/jasa, sasaran penduduk atau KK, nilai, kuota, periode) beserta **penerimanya** agar transparan: siapa mendapat apa, kapan, berapa, dan petugas pencatatnya.
- Alur penerima: **terdaftar → diterima** (tanggal, jumlah, petugas penyalur) atau **dibatalkan** dengan alasan (hak level 3). Tidak ada hapus; tiap langkah masuk `audit_log` (entitas `bantuan_program`/`bantuan_penerima`) dan terlihat di ikon riwayat tiap penerima serta menu Jejak Audit.
- Aturan: satu penerima sekali per program (batal boleh didaftar ulang), kuota ditegakkan, program nonaktif tidak menerima penerima baru, sasaran dikunci setelah ada penerima. Ringkasan jumlah & total tersalur per program, unduh CSV penerima, dan kartu **Bantuan yang Diterima** di halaman penduduk (termasuk bantuan tingkat KK).
- Endpoint: `/bantuan` (+ `/{id}`, `/{id}/penerima`, `/penerima/{pid}/{salurkan,batal,riwayat}`, `/warga`). Portal publik untuk warga belum ada.

## Wadul Warga
Menu **Wadul Warga** (modul `aduan`): tiket pengaduan/aspirasi (`WDL-<tahun>-<urut>`, urutan atomik per desa/tahun) dengan kategori (jalan, penerangan, kebersihan, keamanan, air, fasilitas), prioritas, foto laporan & foto bukti penanganan, serta status **baru → diverifikasi → diproses → dijadwalkan → selesai / ditolak**. Tiap perubahan status masuk ke **riwayat** (timeline) bersama tanggapan petugas. Dashboard: jumlah per status, laporan > 7 hari belum selesai, rata-rata waktu penyelesaian. Saat ini diinput petugas atas nama warga; portal publik pelacakan oleh warga belum ada.

## Jejak audit & riwayat
Menu **Jejak Audit** (modul `audit`, hanya baca; awalnya untuk grup yang boleh mengelola pengguna) menampilkan `audit_log` desa aktif dengan filter data/aksi/tanggal. Halaman **penduduk** dan **keluarga** punya riwayat gabungan: peristiwa (`log_penduduk`), peristiwa keluarga (`log_keluarga`, kolom `detail` berisi nilai lama→baru), dan perubahan data.
- Perubahan data dicatat sebagai **hanya kolom yang berubah** (`{"lama":{..},"baru":{..}}`); kolom sensitif/terenkripsi hanya tampil `***`, hash kata sandi tidak dicatat. Dicatat dalam transaksi yang sama dengan perubahannya (`app.Audit`, `app.Diff` di `internal/app/audit.go`).
- Tercatat: tambah/ubah penduduk, ubah KK (No. KK, alamat, wilayah), **hapus KK** (snapshot KK + seluruh riwayatnya, karena `log_keluarga` ikut terhapus), batal peristiwa, batal surat, unduh KTP asli.
- Menambah aksi baru: panggil `app.Audit(ctx, tx, aksi, entitas, id, data)` lalu tambahkan label `audit.action.<aksi>` di kamus dan di `AUDIT_ACTIONS`.

## Impor & ekspor penduduk
Halaman **Penduduk → Impor / Ekspor** (hak modul Penduduk: lihat riwayat = 1, impor/ekspor = 2, **batalkan impor = 3**). Format **.xlsx** (lembar pertama) atau **.csv** (pemisah `,` `;` tab; UTF-8 atau Latin-1). Template: `GET /penduduk/impor/template`.
- **Alur aman**: *Periksa berkas* (`POST /penduduk/impor/pratinjau`, tidak menyimpan apa pun) menampilkan ringkasan dan masalah per baris+kolom → *Impor* (`POST /penduduk/impor`) memvalidasi ulang dan menyimpan dalam **satu transaksi**. Tanpa opsi `lewati_error`, satu baris bermasalah menolak seluruh berkas; dengan opsi itu, baris sehat diimpor dan **KK yang memuat baris bermasalah dilewati utuh** (KK tidak pernah terpecah). Opsi `buat_wilayah` membuat dusun/RW/RT yang belum ada.
- **Validasi** memakai aturan yang sama dengan input manual (`spec.go`) + aturan impor: NIK ganda di berkas/di desa, No. KK sudah ada, KK wajib punya tepat satu kepala (SHDK 1) dan satu RT, notasi ilmiah Excel pada NIK/No. KK, tanggal `AAAA-BB-HH`/`HH/BB/AAAA`/nomor seri Excel, judul kolom alias (`JK`, `Tgl Lahir`, `No KK`, `SHDK`, …), SHDK berupa kode atau teks. Maks. 8 MB / 20.000 baris.
- **Bisa dibatalkan** (`DELETE /penduduk/impor/{id}`): penduduk/KK/wilayah hasil impor ditandai `impor_id` (migrasi 0017). Pembatalan **ditolak (409, tanpa mengubah apa pun)** bila data hasil impor sudah ada peristiwa, diubah/dikoreksi, ditambah anggota lain, diberi foto/KTP/rumah tangga/iuran, atau wilayahnya dipakai data lain. NIK yang dihapus disimpan di `audit_log` (`impor_batal`).
- **Ekspor** (`GET /penduduk/ekspor?format=xlsx|csv&status=semua&pemisah=;`) memakai kolom yang sama dengan template, jadi bisa diimpor kembali. Sel xlsx bertipe teks (NIK 16 digit tidak rusak di Excel); sel teks yang diawali `= + - @` diberi awalan `'` agar tidak dieksekusi sebagai rumus (dibuang saat impor). Memuat data pribadi: setiap ekspor tercatat di `audit_log` (`ekspor`), dan berkas tidak diserahkan bila pencatatan gagal.
- Jejak: `impor`/`impor_batal`/`ekspor` muncul di **Jejak Audit**; riwayat penduduk menampilkan "diimpor dari berkas X".

## Data Perlu Diperbaiki
Menu **Data Perlu Diperbaiki** (modul `kualitas`, hanya baca, hak awal mengikuti modul Penduduk): pemeriksaan otomatis atas penduduk hidup dan KK desa aktif. Ringkasan jumlah temuan per aturan (cache Redis ±60 dtk, tombol *Periksa ulang*), klik aturan untuk daftar temuan berhalaman dengan tautan ke form perbaikan. Temuan hanya petunjuk, tidak ada data yang diubah.
- Aturan = kondisi SQL murni di `internal/module/kualitas/rules.go` (kode, tingkat error/warn/info, entitas, kondisi). Menambah aturan: satu baris di `Rules` + label `kualitas.rule.<kode>` dan `kualitas.desc.<kode>` di kamus id/en.
- Tercakup: NIK/No. KK sementara (diawali 0), NIK tidak cocok tanggal lahir, kemungkinan ganda (nama+tgl lahir+JK sama), tanpa RT/KK, umur/pendidikan/pekerjaan/hamil/kawin tak wajar, nama orang tua tidak cocok dengan KK, KK tanpa kepala hidup, KK beda wilayah dengan anggota, suami ganda, selisih umur anak-kepala, KK kosong.
- Keterbatasan: NIK ayah/ibu terenkripsi sehingga tidak dibandingkan di SQL; konsistensi orang tua memakai nama dan komposisi KK. Uji beban: 19 aturan pada 100 ribu penduduk ±0,4 dtk tanpa cache.

## Zona waktu & tanggal "hari ini"
Tiap desa punya **zona waktu** (`desa.zona_waktu`: `Asia/Jakarta` WIB bawaan, `Asia/Makassar` WITA, `Asia/Jayapura` WIT; diatur admin platform di menu Desa; migrasi 0018). Semua "tanggal hari ini" (tanggal peristiwa/lapor, peristiwa keluarga, nomor & tanggal surat, tahun default laporan/kas/aduan) memakai `tenant.Today(ctx)` / `tenant.Now(ctx)` (`internal/tenant/zone.go`), **bukan** `current_date` UTC atau `time.Now()` mentah — dulu peristiwa yang dicatat jam 00:00-07:00 WIB tercatat sehari lebih awal.
- Middleware `Tenant` membaca zona desa tiap permintaan (tanpa cache) dan membawanya di context; pool database (`NewTenantPG`) mengatur `TimeZone` sesi sama dengan zona desa sehingga `current_date`/`age()` di SQL laporan ikut benar. Koneksi tanpa desa memakai **UTC** karena batas partisi tahunan dibuat dalam UTC (jangan diubah).
- Indonesia tanpa DST, jadi zona dipetakan ke offset tetap (tanpa bergantung tzdata server).
- Menambah kode yang butuh tanggal hari ini: pakai `tenant.Today(r.Context())`. Uji penjaga `internal/tenant/zone_test.go` gagal bila modul memakai `time.Now().Format("2006-01-02")`, `time.Now().Year()` atau `current_date` di luar ekspresi `age(...)`. Tes memajukan jam lewat `tenant.Clock` (lihat `integration/zona_waktu_test.go`).
- Validasi tanggal "tidak boleh di masa depan" sengaja toleran ±24 jam (selisih zona browser/desa).

## Multi-desa
Satu instalasi banyak desa: `desa_id` di tabel data + RLS + FK komposit + token membawa desa (lihat [docs/DATABASE.md](docs/DATABASE.md#multi-desa-multi-tenant)). Admin platform memilih desa lewat header `X-Desa-ID`; pengguna desa terkunci pada desanya.

## Pengguna, grup & hak akses
- Pengguna terikat satu desa (`users.desa_id`); admin platform (tanpa desa) mengelola desa. Admin desa mengelola pengguna & grup desanya di menu **Pengguna**.
- Grup: **bawaan sistem** (Administrator, Operator; hanya-baca) atau **khusus desa** (dibuat admin desa dengan matriks modul × level 0–3: tidak ada/lihat/ubah/hapus). Modul & grup `platform` tidak bisa diberikan ke pengguna desa (dijaga trigger DB).
- Aturan keamanan (di backend, teruji): tidak boleh memberi hak melebihi hak sendiri (anti-eskalasi), tidak bisa menonaktifkan/mengubah grup akun sendiri, desa harus selalu punya ≥ 1 administrator aktif, tidak bisa mengubah pengguna yang haknya lebih tinggi.
- Sesi: menonaktifkan pengguna / reset password / ganti password sendiri **mencabut semua sesi** (refresh token dihapus, access token lama ditolak seketika via penanda di Redis); mengganti grup pengguna menolak token lama sehingga klien otomatis refresh dengan klaim baru. Hak akses dibaca langsung dari DB, jadi perubahan matriks berlaku segera.

## Auth & akses
JWT access (15 menit) + refresh token opaque di Redis (rotasi), rate-limit login di Redis. Menu sidebar dari `GET /api/v1/me` (modul × level grup: 1 baca, 2 ubah, 3 hapus) — pola `setting_modul` OpenSID.

## Endpoint
`POST /api/v1/auth/{login,refresh,logout}` · `GET /api/v1/me` · `/desa` (admin platform) · `/pengguna` (+ `/{id}/password`) · `/kualitas` (+ `/{kode}`) · `/audit` · `/penduduk/{id}/riwayat` · `/keluarga/{id}/riwayat` · `/laporan/{ringkasan,statistik,piramida,mutasi,wilayah,bumindes/{induk,mutasi,rekap,sementara,ktp,kk}}` · `/surat` (+ `/template`, `/pamong`, `/profil`, `/{id}/{terbitkan,batal,cetak,pdf}`) · `/grup` · `/modul` · `POST /me/password` · `/wilayah` · `/penduduk` (+ `/{id}` GET/PUT, `/referensi`, `/impor{,/pratinjau,/template,/{id}}`, `/ekspor`) · `/keluarga` (+ `/{id}/anggota`) · `/mutasi` (`GET`, `POST /masuk`, `POST /status`, `DELETE /status/{pid}`) · `GET /healthz`
