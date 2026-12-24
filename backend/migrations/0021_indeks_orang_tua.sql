-- 0021: blind index NIK ayah/ibu untuk silsilah keluarga.
-- nik_ayah/nik_ibu tersimpan terenkripsi (kunci per NIK anak, nonce acak) sehingga tidak bisa di-JOIN.
-- Kolom *_idx = HMAC-SHA256(NIK orang tua) hex (kunci turunan DATA_KEY), deterministik -> bisa dicari/di-JOIN ke penduduk.nik
-- lewat hash yang sama. Diisi aplikasi saat simpan dan di-backfill saat start (penduduk.BackfillParentIndex).
ALTER TABLE penduduk_detail
    ADD COLUMN nik_ayah_idx text CHECK (nik_ayah_idx IS NULL OR nik_ayah_idx ~ '^[0-9a-f]{64}$'),
    ADD COLUMN nik_ibu_idx  text CHECK (nik_ibu_idx  IS NULL OR nik_ibu_idx  ~ '^[0-9a-f]{64}$');
CREATE INDEX penduduk_detail_nik_ayah_idx ON penduduk_detail (nik_ayah_idx) WHERE nik_ayah_idx IS NOT NULL;
CREATE INDEX penduduk_detail_nik_ibu_idx  ON penduduk_detail (nik_ibu_idx)  WHERE nik_ibu_idx  IS NOT NULL;
