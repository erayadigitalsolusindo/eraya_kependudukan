-- 0026: foto bukti penerimaan bantuan (boleh lebih dari satu per penerima).
CREATE TABLE bantuan_foto (
    id          bigserial PRIMARY KEY,
    desa_id     int NOT NULL DEFAULT current_desa() REFERENCES desa(id),
    penerima_id bigint NOT NULL,
    tipe        text NOT NULL CHECK (tipe IN ('image/jpeg', 'image/png', 'image/webp')),
    data        bytea NOT NULL CHECK (octet_length(data) <= 2097152),
    diunggah_oleh bigint REFERENCES users(id),
    created_at  timestamptz NOT NULL DEFAULT now(),
    FOREIGN KEY (desa_id, penerima_id) REFERENCES bantuan_penerima (desa_id, id)
);
CREATE INDEX bantuan_foto_idx ON bantuan_foto (penerima_id, id);
ALTER TABLE bantuan_foto ENABLE ROW LEVEL SECURITY;
ALTER TABLE bantuan_foto FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON bantuan_foto USING (desa_id = current_desa()) WITH CHECK (desa_id = current_desa());
