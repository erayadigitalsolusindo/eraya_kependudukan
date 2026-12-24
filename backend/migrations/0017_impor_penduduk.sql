-- 0017: impor data penduduk dari CSV/Excel yang bisa dibatalkan.
-- Satu impor = satu baris impor_batch; penduduk/keluarga/wilayah yang dibuatnya ditandai impor_id
-- sehingga seluruh impor dapat dibatalkan selama datanya belum dipakai/diubah.

CREATE TABLE impor_batch (
    id               bigserial PRIMARY KEY,
    desa_id          int NOT NULL DEFAULT current_desa() REFERENCES desa(id),
    nama_file        text NOT NULL CHECK (char_length(nama_file) <= 200),
    jumlah_penduduk  int NOT NULL DEFAULT 0,
    jumlah_keluarga  int NOT NULL DEFAULT 0,
    jumlah_wilayah   int NOT NULL DEFAULT 0,
    dilewati         int NOT NULL DEFAULT 0,          -- baris bermasalah yang tidak diimpor (mode lewati)
    status           text NOT NULL DEFAULT 'selesai' CHECK (status IN ('selesai', 'dibatalkan')),
    created_by       bigint REFERENCES users(id),
    created_at       timestamptz NOT NULL DEFAULT now(),
    dibatalkan_oleh  bigint REFERENCES users(id),
    dibatalkan_at    timestamptz,
    UNIQUE (desa_id, id)
);
CREATE INDEX impor_batch_desa_idx ON impor_batch (desa_id, id DESC);

ALTER TABLE impor_batch ENABLE ROW LEVEL SECURITY;
ALTER TABLE impor_batch FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON impor_batch USING (desa_id = current_desa()) WITH CHECK (desa_id = current_desa());

-- Penanda asal data. FK komposit (desa_id, impor_id): tidak mungkin menautkan impor milik desa lain.
ALTER TABLE penduduk ADD COLUMN impor_id bigint;
ALTER TABLE keluarga ADD COLUMN impor_id bigint;
ALTER TABLE wilayah  ADD COLUMN impor_id bigint;
ALTER TABLE penduduk ADD CONSTRAINT penduduk_impor_fk FOREIGN KEY (desa_id, impor_id) REFERENCES impor_batch (desa_id, id);
ALTER TABLE keluarga ADD CONSTRAINT keluarga_impor_fk FOREIGN KEY (desa_id, impor_id) REFERENCES impor_batch (desa_id, id);
ALTER TABLE wilayah  ADD CONSTRAINT wilayah_impor_fk  FOREIGN KEY (desa_id, impor_id) REFERENCES impor_batch (desa_id, id);
CREATE INDEX penduduk_impor_idx ON penduduk (impor_id) WHERE impor_id IS NOT NULL;
CREATE INDEX keluarga_impor_idx ON keluarga (impor_id) WHERE impor_id IS NOT NULL;
CREATE INDEX wilayah_impor_idx  ON wilayah (impor_id)  WHERE impor_id IS NOT NULL;

COMMENT ON TABLE impor_batch IS 'Riwayat impor penduduk (CSV/Excel). Impor dapat dibatalkan (status dibatalkan) selama data hasil impor belum diubah/dipakai.';
COMMENT ON COLUMN penduduk.impor_id IS 'Impor yang membuat baris ini (NULL = diinput manual).';
