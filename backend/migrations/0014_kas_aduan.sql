-- 0014: (1) buku kas & iuran warga — pencatatan sederhana uang masuk/keluar (tanpa debit-kredit);
--       (2) Wadul Warga — pengaduan & aspirasi dengan tiket, riwayat status, dan foto.
-- Semua tabel per desa (desa_id + RLS + FK komposit), pola sama dengan modul lain.

-- ================================================================ KAS & IURAN
-- Jenis iuran (mis. "Kebersihan" Rp25.000/bulan). Nominal bisa diubah per tagihan.
CREATE TABLE iuran_jenis (
    id         bigserial PRIMARY KEY,
    desa_id    int NOT NULL DEFAULT current_desa() REFERENCES desa(id),
    nama       text NOT NULL CHECK (char_length(nama) BETWEEN 1 AND 60),
    nominal    bigint NOT NULL DEFAULT 0 CHECK (nominal >= 0 AND nominal <= 100000000000),
    aktif      boolean NOT NULL DEFAULT true,
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (desa_id, id),
    UNIQUE (desa_id, nama)
);

-- Buku kas: satu baris = satu uang masuk atau keluar. Saldo = total masuk − total keluar (yang sah).
-- Transaksi tidak dihapus, hanya dibatalkan dengan alasan (jejak audit).
CREATE TABLE kas_transaksi (
    id           bigserial PRIMARY KEY,
    desa_id      int NOT NULL DEFAULT current_desa() REFERENCES desa(id),
    tanggal      date NOT NULL,
    jenis        text NOT NULL CHECK (jenis IN ('masuk', 'keluar')),
    kategori     text NOT NULL CHECK (char_length(kategori) BETWEEN 1 AND 60),
    jumlah       bigint NOT NULL CHECK (jumlah > 0 AND jumlah <= 100000000000),
    pihak        text CHECK (pihak IS NULL OR char_length(pihak) <= 120),        -- dari/untuk siapa
    keterangan   text CHECK (keterangan IS NULL OR char_length(keterangan) <= 500),
    tagihan_id   bigint,                                                         -- terisi bila berasal dari pembayaran iuran
    status       text NOT NULL DEFAULT 'sah' CHECK (status IN ('sah', 'batal')),
    alasan_batal text,
    dibuat_oleh  bigint REFERENCES users(id),
    created_at   timestamptz NOT NULL DEFAULT now(),
    UNIQUE (desa_id, id),
    CHECK (status = 'sah' OR alasan_batal IS NOT NULL)
);
CREATE INDEX kas_transaksi_tgl_idx ON kas_transaksi (desa_id, tanggal DESC, id DESC);
CREATE INDEX kas_transaksi_tagihan_idx ON kas_transaksi (tagihan_id) WHERE tagihan_id IS NOT NULL;

-- Tagihan iuran per keluarga per bulan. Lunas = ada transaksi kas masuk yang sah.
CREATE TABLE iuran_tagihan (
    id            bigserial PRIMARY KEY,
    desa_id       int NOT NULL DEFAULT current_desa() REFERENCES desa(id),
    jenis_id      bigint NOT NULL,
    keluarga_id   bigint NOT NULL,
    periode       char(7) NOT NULL CHECK (periode ~ '^[0-9]{4}-(0[1-9]|1[0-2])$'),
    nominal       bigint NOT NULL CHECK (nominal >= 0 AND nominal <= 100000000000),
    status        text NOT NULL DEFAULT 'belum' CHECK (status IN ('belum', 'lunas')),
    tanggal_bayar date,
    transaksi_id  bigint,
    created_at    timestamptz NOT NULL DEFAULT now(),
    UNIQUE (desa_id, id),
    UNIQUE (desa_id, jenis_id, keluarga_id, periode),
    FOREIGN KEY (desa_id, jenis_id)     REFERENCES iuran_jenis (desa_id, id),
    FOREIGN KEY (desa_id, keluarga_id)  REFERENCES keluarga (desa_id, id) ON DELETE CASCADE,
    FOREIGN KEY (desa_id, transaksi_id) REFERENCES kas_transaksi (desa_id, id),
    CHECK ((status = 'lunas') = (transaksi_id IS NOT NULL))
);
CREATE INDEX iuran_tagihan_periode_idx ON iuran_tagihan (desa_id, periode, status);
CREATE INDEX iuran_tagihan_keluarga_idx ON iuran_tagihan (desa_id, keluarga_id);

-- ================================================================ WADUL WARGA
CREATE TABLE aduan_counter (
    desa_id  int NOT NULL DEFAULT current_desa() REFERENCES desa(id),
    tahun    smallint NOT NULL,
    terakhir int NOT NULL DEFAULT 0,
    PRIMARY KEY (desa_id, tahun)
);

CREATE TABLE aduan (
    id           bigserial PRIMARY KEY,
    desa_id      int NOT NULL DEFAULT current_desa() REFERENCES desa(id),
    nomor        text NOT NULL,                                                  -- nomor tiket, mis. WDL-2026-0012
    jenis        text NOT NULL DEFAULT 'pengaduan' CHECK (jenis IN ('pengaduan', 'aspirasi')),
    kategori     text NOT NULL CHECK (kategori IN ('jalan', 'penerangan', 'kebersihan', 'keamanan', 'air', 'fasilitas', 'lainnya')),
    judul        text NOT NULL CHECK (char_length(judul) BETWEEN 1 AND 150),
    deskripsi    text NOT NULL CHECK (char_length(deskripsi) BETWEEN 1 AND 3000),
    lokasi       text CHECK (lokasi IS NULL OR char_length(lokasi) <= 200),
    wilayah_id   int,
    prioritas    text NOT NULL DEFAULT 'normal' CHECK (prioritas IN ('normal', 'mendesak')),
    status       text NOT NULL DEFAULT 'baru' CHECK (status IN ('baru', 'diverifikasi', 'diproses', 'dijadwalkan', 'selesai', 'ditolak')),
    jadwal       date,                                                           -- rencana penanganan
    petugas      text CHECK (petugas IS NULL OR char_length(petugas) <= 120),    -- penanggung jawab
    penduduk_id  bigint,                                                         -- pelapor terdaftar (opsional)
    pelapor_nama text CHECK (pelapor_nama IS NULL OR char_length(pelapor_nama) <= 120),
    kontak       text CHECK (kontak IS NULL OR char_length(kontak) <= 40),
    anonim       boolean NOT NULL DEFAULT false,                                 -- identitas pelapor disembunyikan dari tampilan umum
    dibuat_oleh  bigint REFERENCES users(id),
    created_at   timestamptz NOT NULL DEFAULT now(),
    updated_at   timestamptz NOT NULL DEFAULT now(),
    selesai_at   timestamptz,
    UNIQUE (desa_id, id),
    UNIQUE (desa_id, nomor),
    FOREIGN KEY (desa_id, wilayah_id)  REFERENCES wilayah (desa_id, id),
    FOREIGN KEY (desa_id, penduduk_id) REFERENCES penduduk (desa_id, id),
    CHECK (status <> 'dijadwalkan' OR jadwal IS NOT NULL)
);
CREATE INDEX aduan_list_idx ON aduan (desa_id, status, id DESC);
CREATE INDEX aduan_kategori_idx ON aduan (desa_id, kategori);

-- Riwayat (timeline) tiap perubahan status / tanggapan petugas.
CREATE TABLE aduan_riwayat (
    id         bigserial PRIMARY KEY,
    desa_id    int NOT NULL DEFAULT current_desa() REFERENCES desa(id),
    aduan_id   bigint NOT NULL,
    status     text NOT NULL CHECK (status IN ('baru', 'diverifikasi', 'diproses', 'dijadwalkan', 'selesai', 'ditolak')),
    catatan    text CHECK (catatan IS NULL OR char_length(catatan) <= 1000),
    oleh       bigint REFERENCES users(id),
    created_at timestamptz NOT NULL DEFAULT now(),
    FOREIGN KEY (desa_id, aduan_id) REFERENCES aduan (desa_id, id) ON DELETE CASCADE
);
CREATE INDEX aduan_riwayat_idx ON aduan_riwayat (aduan_id, id);

-- Foto laporan (tahap 'laporan') dan foto bukti penanganan (tahap 'bukti').
CREATE TABLE aduan_foto (
    id         bigserial PRIMARY KEY,
    desa_id    int NOT NULL DEFAULT current_desa() REFERENCES desa(id),
    aduan_id   bigint NOT NULL,
    tahap      text NOT NULL DEFAULT 'laporan' CHECK (tahap IN ('laporan', 'bukti')),
    tipe       text NOT NULL CHECK (tipe IN ('image/jpeg', 'image/png', 'image/webp')),
    data       bytea NOT NULL CHECK (octet_length(data) <= 2097152),
    created_at timestamptz NOT NULL DEFAULT now(),
    FOREIGN KEY (desa_id, aduan_id) REFERENCES aduan (desa_id, id) ON DELETE CASCADE
);
CREATE INDEX aduan_foto_idx ON aduan_foto (aduan_id, id);

-- ================================================================ RLS
DO $$
DECLARE t text;
BEGIN
    FOREACH t IN ARRAY ARRAY['iuran_jenis', 'kas_transaksi', 'iuran_tagihan', 'aduan_counter', 'aduan', 'aduan_riwayat', 'aduan_foto'] LOOP
        EXECUTE format('ALTER TABLE %I ENABLE ROW LEVEL SECURITY', t);
        EXECUTE format('ALTER TABLE %I FORCE ROW LEVEL SECURITY', t);
        EXECUTE format('CREATE POLICY tenant_isolation ON %I USING (desa_id = current_desa()) WITH CHECK (desa_id = current_desa())', t);
    END LOOP;
END $$;

-- ================================================================ menu & hak akses
-- Dua modul baru setelah Layanan Surat. Hak awal mengikuti modul Surat pada tiap grup
-- (Administrator: penuh; Operator: ubah; grup khusus desa: sama dengan hak Surat-nya).
UPDATE modul SET urut = urut + 2 WHERE urut > 6 AND slug <> 'desa';
INSERT INTO modul (slug, nama, url, ikon, urut) VALUES
    ('kas',   'Kas & Iuran',  '/kas',   'fa-wallet',           7),
    ('aduan', 'Wadul Warga',  '/aduan', 'fa-comments',         8);
INSERT INTO grup_akses (grup_id, modul_id, level)
SELECT ga.grup_id, m.id, ga.level
FROM grup_akses ga
JOIN modul s ON s.id = ga.modul_id AND s.slug = 'surat'
CROSS JOIN modul m WHERE m.slug IN ('kas', 'aduan');
INSERT INTO grup_akses (grup_id, modul_id, level)
SELECT g.id, m.id, 3 FROM grup g CROSS JOIN modul m
WHERE g.nama = 'Super Admin' AND m.slug IN ('kas', 'aduan')
ON CONFLICT DO NOTHING;

COMMENT ON TABLE kas_transaksi IS 'Buku kas sederhana: uang masuk/keluar per desa. Saldo = masuk − keluar (status sah). Koreksi = batalkan + catat ulang.';
COMMENT ON TABLE iuran_tagihan IS 'Tagihan iuran per keluarga per bulan; lunas bila ada transaksi kas masuk yang sah (transaksi_id).';
COMMENT ON TABLE aduan IS 'Pengaduan/aspirasi warga (Wadul Warga) dengan tiket dan status penanganan.';
