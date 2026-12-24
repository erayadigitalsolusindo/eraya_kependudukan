-- 0022: struktur organisasi yang dinamis (mis. pengurus RW: seksi/bidang beserta anggotanya).
-- Unit berbentuk pohon (parent_id) dan bebas diubah/ditambah kapan saja oleh pengelola desa.
-- Keanggotaan tidak dihapus saat orang berganti: diberi tanggal selesai agar riwayat kepengurusan tetap ada.

CREATE TABLE struktur_unit (
    id         bigserial PRIMARY KEY,
    desa_id    int NOT NULL DEFAULT current_desa() REFERENCES desa(id),
    parent_id  bigint,
    nama       text NOT NULL CHECK (char_length(nama) BETWEEN 1 AND 100),
    jenis      text NOT NULL DEFAULT 'Seksi' CHECK (char_length(jenis) BETWEEN 1 AND 40),  -- teks bebas: Pengurus, Seksi, Bidang, Koordinator, ...
    keterangan text CHECK (keterangan IS NULL OR char_length(keterangan) <= 500),
    urut       int NOT NULL DEFAULT 0,
    aktif      boolean NOT NULL DEFAULT true,
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (desa_id, id),
    FOREIGN KEY (desa_id, parent_id) REFERENCES struktur_unit (desa_id, id),
    CHECK (parent_id IS NULL OR parent_id <> id)
);
CREATE INDEX struktur_unit_parent_idx ON struktur_unit (desa_id, parent_id, urut);

CREATE TABLE struktur_anggota (
    id          bigserial PRIMARY KEY,
    desa_id     int NOT NULL DEFAULT current_desa() REFERENCES desa(id),
    unit_id     bigint NOT NULL,
    penduduk_id bigint REFERENCES penduduk(id) ON DELETE SET NULL,   -- opsional: tautan ke data warga
    nama        text NOT NULL CHECK (char_length(nama) BETWEEN 1 AND 100),
    jabatan     text NOT NULL DEFAULT 'Anggota' CHECK (char_length(jabatan) BETWEEN 1 AND 60),
    urut        int NOT NULL DEFAULT 0,
    mulai       date NOT NULL DEFAULT current_date,
    selesai     date,                                                  -- NULL = masih menjabat
    created_at  timestamptz NOT NULL DEFAULT now(),
    UNIQUE (desa_id, id),
    FOREIGN KEY (desa_id, unit_id) REFERENCES struktur_unit (desa_id, id),
    CHECK (selesai IS NULL OR selesai >= mulai)
);
CREATE INDEX struktur_anggota_unit_idx ON struktur_anggota (desa_id, unit_id, urut) WHERE selesai IS NULL;
CREATE INDEX struktur_anggota_penduduk_idx ON struktur_anggota (penduduk_id) WHERE penduduk_id IS NOT NULL;

DO $$
DECLARE t text;
BEGIN
    FOREACH t IN ARRAY ARRAY['struktur_unit', 'struktur_anggota'] LOOP
        EXECUTE format('ALTER TABLE %I ENABLE ROW LEVEL SECURITY', t);
        EXECUTE format('ALTER TABLE %I FORCE ROW LEVEL SECURITY', t);
        EXECUTE format('CREATE POLICY tenant_isolation ON %I USING (desa_id = current_desa()) WITH CHECK (desa_id = current_desa())', t);
    END LOOP;
END $$;

-- Modul menu "Struktur Organisasi": hak sama dengan modul Surat (Administrator penuh, Operator ubah, dst.).
INSERT INTO modul (slug, nama, url, ikon, urut)
SELECT 'struktur', 'Struktur Organisasi', '/struktur', 'fa-sitemap', coalesce(max(urut), 0) + 1 FROM modul;

INSERT INTO grup_akses (grup_id, modul_id, level)
SELECT ga.grup_id, m.id, ga.level
FROM grup_akses ga
JOIN modul s ON s.id = ga.modul_id AND s.slug = 'surat'
CROSS JOIN modul m WHERE m.slug = 'struktur'
ON CONFLICT DO NOTHING;
INSERT INTO grup_akses (grup_id, modul_id, level)
SELECT g.id, m.id, 3 FROM grup g CROSS JOIN modul m
WHERE g.nama = 'Super Admin' AND m.slug = 'struktur'
ON CONFLICT DO NOTHING;
