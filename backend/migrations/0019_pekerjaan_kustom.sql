-- 0019: pekerjaan "Lainnya" dinamis dengan persetujuan Administrator.
-- Penduduk yang memilih pekerjaan "Lainnya" (kode 29) wajib mengisi keterangan (penduduk_detail.pekerjaan_lain).
-- Keterangan baru otomatis masuk antrean usulan (status 'menunggu'). Setelah Administrator menyetujui, usulan
-- mendapat kode >= 100 (unik per desa), muncul di pilihan pekerjaan desa itu, dan penduduk yang memakai teks yang sama
-- dipindahkan ke kode baru. Bila ditolak, penduduk tetap tercatat "Lainnya" + keterangan.

ALTER TABLE penduduk_detail ADD COLUMN pekerjaan_lain text CHECK (pekerjaan_lain IS NULL OR char_length(pekerjaan_lain) BETWEEN 1 AND 100);
COMMENT ON COLUMN penduduk_detail.pekerjaan_lain IS 'Keterangan pekerjaan bila penduduk.pekerjaan = 29 (Lainnya) dan belum disetujui menjadi pekerjaan tersendiri.';

CREATE TABLE pekerjaan_kustom (
    id            bigserial PRIMARY KEY,
    desa_id       int NOT NULL DEFAULT current_desa() REFERENCES desa(id),
    nama          text NOT NULL CHECK (char_length(nama) BETWEEN 2 AND 100),
    status        text NOT NULL DEFAULT 'menunggu' CHECK (status IN ('menunggu', 'disetujui', 'ditolak')),
    kode          smallint CHECK (kode BETWEEN 100 AND 32000),   -- terisi saat disetujui; dipakai di penduduk.pekerjaan
    alasan        text CHECK (alasan IS NULL OR char_length(alasan) <= 300),
    diajukan_oleh bigint REFERENCES users(id),
    diputuskan_oleh bigint REFERENCES users(id),
    diputuskan_at timestamptz,
    created_at    timestamptz NOT NULL DEFAULT now(),
    UNIQUE (desa_id, id),
    CHECK ((status = 'disetujui') = (kode IS NOT NULL))
);
CREATE UNIQUE INDEX pekerjaan_kustom_nama_uq ON pekerjaan_kustom (desa_id, lower(nama));
CREATE UNIQUE INDEX pekerjaan_kustom_kode_uq ON pekerjaan_kustom (desa_id, kode) WHERE kode IS NOT NULL;
CREATE INDEX pekerjaan_kustom_status_idx ON pekerjaan_kustom (desa_id, status, id);

ALTER TABLE pekerjaan_kustom ENABLE ROW LEVEL SECURITY;
ALTER TABLE pekerjaan_kustom FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON pekerjaan_kustom USING (desa_id = current_desa()) WITH CHECK (desa_id = current_desa());

-- Modul "Pekerjaan Usulan": hanya Administrator (dan Super Admin) yang menyetujui.
INSERT INTO modul (slug, nama, url, ikon, urut)
SELECT 'pekerjaan', 'Persetujuan Pekerjaan', '/pekerjaan', 'fa-briefcase', coalesce(max(urut), 0) + 1 FROM modul;

INSERT INTO grup_akses (grup_id, modul_id, level)
SELECT g.id, m.id, 3 FROM grup g CROSS JOIN modul m
WHERE g.nama IN ('Administrator', 'Super Admin') AND m.slug = 'pekerjaan'
ON CONFLICT DO NOTHING;
