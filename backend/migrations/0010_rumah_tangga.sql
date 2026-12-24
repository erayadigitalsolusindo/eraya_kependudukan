-- 0010: rumah tangga — satu rumah/bangunan hunian beserta penghuninya (indikator jumlah rumah),
-- dengan alamat, patokan, koordinat, dan foto (banyak) sebagai petunjuk bagi kurir.

CREATE TABLE rumah_tangga (
    id         bigserial PRIMARY KEY,
    desa_id    int NOT NULL DEFAULT current_desa() REFERENCES desa(id),
    no_rumah   text,                       -- nomor/kode rumah (mis. "12A")
    nama       text,                       -- sebutan, mis. "Rumah Pak Budi"
    wilayah_id int NOT NULL,
    alamat     text,
    patokan    text,                       -- petunjuk lokasi untuk kurir
    latitude   double precision CHECK (latitude  IS NULL OR latitude  BETWEEN -90 AND 90),
    longitude  double precision CHECK (longitude IS NULL OR longitude BETWEEN -180 AND 180),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (desa_id, id),
    FOREIGN KEY (desa_id, wilayah_id) REFERENCES wilayah (desa_id, id)
);
CREATE INDEX rumah_tangga_wilayah_idx ON rumah_tangga (desa_id, wilayah_id);

ALTER TABLE penduduk ADD COLUMN rumah_tangga_id bigint;
ALTER TABLE penduduk ADD CONSTRAINT penduduk_rumah_tangga_fk
    FOREIGN KEY (desa_id, rumah_tangga_id) REFERENCES rumah_tangga (desa_id, id);
CREATE INDEX penduduk_rumah_tangga_idx ON penduduk (rumah_tangga_id) WHERE rumah_tangga_id IS NOT NULL;

CREATE TABLE rumah_tangga_foto (
    id              bigserial PRIMARY KEY,
    desa_id         int NOT NULL DEFAULT current_desa() REFERENCES desa(id),
    rumah_tangga_id bigint NOT NULL,
    tipe            text NOT NULL CHECK (tipe IN ('image/jpeg', 'image/png', 'image/webp')),
    data            bytea NOT NULL CHECK (octet_length(data) <= 2097152),
    keterangan      text,
    created_at      timestamptz NOT NULL DEFAULT now(),
    FOREIGN KEY (desa_id, rumah_tangga_id) REFERENCES rumah_tangga (desa_id, id) ON DELETE CASCADE
);
CREATE INDEX rumah_tangga_foto_rt_idx ON rumah_tangga_foto (rumah_tangga_id, id);

ALTER TABLE rumah_tangga      ENABLE ROW LEVEL SECURITY;
ALTER TABLE rumah_tangga      FORCE ROW LEVEL SECURITY;
ALTER TABLE rumah_tangga_foto ENABLE ROW LEVEL SECURITY;
ALTER TABLE rumah_tangga_foto FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON rumah_tangga      USING (desa_id = current_desa()) WITH CHECK (desa_id = current_desa());
CREATE POLICY tenant_isolation ON rumah_tangga_foto USING (desa_id = current_desa()) WITH CHECK (desa_id = current_desa());

-- Modul menu: tepat setelah Keluarga; hak akses mengikuti hak modul Keluarga pada tiap grup.
UPDATE modul SET urut = urut + 1 WHERE urut > 4;
INSERT INTO modul (slug, nama, url, ikon, urut) VALUES ('rumah_tangga', 'Rumah Tangga', '/rumah-tangga', 'fa-house-user', 5);
INSERT INTO grup_akses (grup_id, modul_id, level)
SELECT ga.grup_id, (SELECT id FROM modul WHERE slug = 'rumah_tangga'), ga.level
FROM grup_akses ga JOIN modul m ON m.id = ga.modul_id AND m.slug = 'keluarga';
