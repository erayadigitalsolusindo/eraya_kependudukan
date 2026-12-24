-- 0025: Bantuan — program bantuan (sosial/pemerintah/swasta) beserta penerimanya, supaya
-- siapa yang mendapat apa, kapan, dan siapa petugas yang mencatat terekam dan transparan.
-- Penerima tidak dihapus, hanya dibatalkan dengan alasan; setiap perubahan masuk ke audit_log.

CREATE TABLE bantuan_program (
    id         bigserial PRIMARY KEY,
    desa_id    int NOT NULL DEFAULT current_desa() REFERENCES desa(id),
    nama       text NOT NULL CHECK (char_length(nama) BETWEEN 1 AND 120),
    sumber     text NOT NULL CHECK (sumber IN ('pusat', 'provinsi', 'kabupaten', 'desa', 'swasta', 'lainnya')),
    jenis      text NOT NULL CHECK (jenis IN ('uang', 'barang', 'jasa')),
    sasaran    text NOT NULL CHECK (sasaran IN ('penduduk', 'keluarga')),
    nilai      bigint NOT NULL DEFAULT 0 CHECK (nilai >= 0 AND nilai <= 100000000000),   -- nominal per penerima (uang) / perkiraan nilai
    bentuk     text CHECK (bentuk IS NULL OR char_length(bentuk) <= 120),                -- mis. "Beras 10 kg"
    kuota      int CHECK (kuota IS NULL OR kuota > 0),
    mulai      date NOT NULL,
    selesai    date,
    keterangan text CHECK (keterangan IS NULL OR char_length(keterangan) <= 1000),
    aktif      boolean NOT NULL DEFAULT true,
    dibuat_oleh bigint REFERENCES users(id),
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (desa_id, id),
    UNIQUE (desa_id, nama),
    CHECK (selesai IS NULL OR selesai >= mulai)
);

CREATE TABLE bantuan_penerima (
    id            bigserial PRIMARY KEY,
    desa_id       int NOT NULL DEFAULT current_desa() REFERENCES desa(id),
    program_id    bigint NOT NULL,
    penduduk_id   bigint,
    keluarga_id   bigint,
    status        text NOT NULL DEFAULT 'terdaftar' CHECK (status IN ('terdaftar', 'diterima', 'batal')),
    tanggal_terima date,
    jumlah        bigint CHECK (jumlah IS NULL OR (jumlah >= 0 AND jumlah <= 100000000000)),
    catatan       text CHECK (catatan IS NULL OR char_length(catatan) <= 500),
    alasan_batal  text CHECK (alasan_batal IS NULL OR char_length(alasan_batal) <= 500),
    didaftar_oleh bigint REFERENCES users(id),
    disalurkan_oleh bigint REFERENCES users(id),
    created_at    timestamptz NOT NULL DEFAULT now(),
    updated_at    timestamptz NOT NULL DEFAULT now(),
    UNIQUE (desa_id, id),
    FOREIGN KEY (desa_id, program_id)  REFERENCES bantuan_program (desa_id, id),
    FOREIGN KEY (desa_id, penduduk_id) REFERENCES penduduk (desa_id, id),
    FOREIGN KEY (desa_id, keluarga_id) REFERENCES keluarga (desa_id, id),
    CHECK ((penduduk_id IS NULL) <> (keluarga_id IS NULL)),                      -- tepat satu penerima
    CHECK ((status = 'diterima') = (tanggal_terima IS NOT NULL)),
    CHECK ((status = 'batal') = (alasan_batal IS NOT NULL))
);
-- Satu penerima hanya sekali per program (yang dibatalkan boleh didaftarkan ulang).
CREATE UNIQUE INDEX bantuan_penerima_penduduk_uq ON bantuan_penerima (program_id, penduduk_id) WHERE penduduk_id IS NOT NULL AND status <> 'batal';
CREATE UNIQUE INDEX bantuan_penerima_keluarga_uq ON bantuan_penerima (program_id, keluarga_id) WHERE keluarga_id IS NOT NULL AND status <> 'batal';
CREATE INDEX bantuan_penerima_program_idx ON bantuan_penerima (desa_id, program_id, status, id DESC);
CREATE INDEX bantuan_penerima_penduduk_idx ON bantuan_penerima (penduduk_id) WHERE penduduk_id IS NOT NULL;
CREATE INDEX bantuan_penerima_keluarga_idx ON bantuan_penerima (keluarga_id) WHERE keluarga_id IS NOT NULL;

DO $$
DECLARE t text;
BEGIN
    FOREACH t IN ARRAY ARRAY['bantuan_program', 'bantuan_penerima'] LOOP
        EXECUTE format('ALTER TABLE %I ENABLE ROW LEVEL SECURITY', t);
        EXECUTE format('ALTER TABLE %I FORCE ROW LEVEL SECURITY', t);
        EXECUTE format('CREATE POLICY tenant_isolation ON %I USING (desa_id = current_desa()) WITH CHECK (desa_id = current_desa())', t);
    END LOOP;
END $$;

-- Modul menu "Bantuan": hak awal sama dengan modul Surat (Administrator penuh, Operator ubah, dst.).
INSERT INTO modul (slug, nama, url, ikon, urut)
SELECT 'bantuan', 'Bantuan', '/bantuan', 'fa-hand-holding-heart', coalesce(max(urut), 0) + 1 FROM modul;

INSERT INTO grup_akses (grup_id, modul_id, level)
SELECT ga.grup_id, m.id, ga.level
FROM grup_akses ga
JOIN modul s ON s.id = ga.modul_id AND s.slug = 'surat'
CROSS JOIN modul m WHERE m.slug = 'bantuan'
ON CONFLICT DO NOTHING;
INSERT INTO grup_akses (grup_id, modul_id, level)
SELECT g.id, m.id, 3 FROM grup g CROSS JOIN modul m
WHERE g.nama = 'Super Admin' AND m.slug = 'bantuan'
ON CONFLICT DO NOTHING;

COMMENT ON TABLE bantuan_penerima IS 'Penerima bantuan per program (penduduk atau KK). Tidak dihapus: dibatalkan dengan alasan; perubahan tercatat di audit_log.';
