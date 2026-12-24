-- 0011: berkas KTP (depan/belakang) terenkripsi + metadata; kolom sensitif penduduk_detail disimpan terenkripsi per NIK.

-- Nilai nik_ayah/nik_ibu kini berupa ciphertext; format 16 digit divalidasi aplikasi sebelum enkripsi.
ALTER TABLE penduduk_detail DROP CONSTRAINT IF EXISTS penduduk_detail_nik_ayah_check;
ALTER TABLE penduduk_detail DROP CONSTRAINT IF EXISTS penduduk_detail_nik_ibu_check;

CREATE TABLE penduduk_ktp (
    penduduk_id bigint NOT NULL,
    sisi        text NOT NULL CHECK (sisi IN ('depan', 'belakang')),
    desa_id     int NOT NULL DEFAULT current_desa() REFERENCES desa(id),
    -- metadata (tidak terenkripsi)
    tipe        text NOT NULL CHECK (tipe IN ('image/jpeg', 'image/png', 'image/webp')),
    ukuran      integer NOT NULL CHECK (ukuran > 0),               -- ukuran berkas asli (byte)
    diunggah_oleh bigint REFERENCES users(id),
    updated_at  timestamptz NOT NULL DEFAULT now(),
    -- isi berkas: nonce || ciphertext AES-256-GCM, kunci diturunkan dari NIK (lihat internal/crypt)
    data        bytea NOT NULL CHECK (octet_length(data) <= 5242880),
    PRIMARY KEY (penduduk_id, sisi),
    FOREIGN KEY (desa_id, penduduk_id) REFERENCES penduduk (desa_id, id) ON DELETE CASCADE
);
ALTER TABLE penduduk_ktp ENABLE ROW LEVEL SECURITY;
ALTER TABLE penduduk_ktp FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON penduduk_ktp USING (desa_id = current_desa()) WITH CHECK (desa_id = current_desa());
