-- 0008: pas foto penduduk + nominal penghasilan (dasar indeks kemiskinan).
ALTER TABLE penduduk_detail ADD COLUMN penghasilan bigint CHECK (penghasilan IS NULL OR penghasilan >= 0);

-- Foto dipisah dari penduduk_detail agar to_jsonb(d) (detail & audit) tidak ikut membawa biner.
CREATE TABLE penduduk_foto (
    penduduk_id bigint PRIMARY KEY REFERENCES penduduk(id) ON DELETE CASCADE,
    desa_id     int NOT NULL DEFAULT current_desa() REFERENCES desa(id),
    tipe        text NOT NULL CHECK (tipe IN ('image/jpeg', 'image/png', 'image/webp')),
    data        bytea NOT NULL CHECK (octet_length(data) <= 2097152),
    updated_at  timestamptz NOT NULL DEFAULT now()
);
ALTER TABLE penduduk_foto ENABLE ROW LEVEL SECURITY;
ALTER TABLE penduduk_foto FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON penduduk_foto USING (desa_id = current_desa()) WITH CHECK (desa_id = current_desa());
