-- 0026: template bawaan dapat diedit per desa tanpa menyalin.
-- Mengubah template bawaan membuat "versi desa" (baris milik desa dengan bawaan_id = id template bawaan, kode sama).
-- Daftar template menampilkan versi desa sebagai pengganti bawaannya; "kembalikan ke bawaan" = menghapus versi desa.
-- Template bawaan sendiri (desa_id NULL) tidak pernah diubah.
ALTER TABLE surat_template ADD COLUMN bawaan_id bigint REFERENCES surat_template(id) ON DELETE CASCADE;
CREATE UNIQUE INDEX surat_template_bawaan_uq ON surat_template (desa_id, bawaan_id) WHERE bawaan_id IS NOT NULL;
ALTER TABLE surat_template ADD CONSTRAINT surat_template_bawaan_chk CHECK (bawaan_id IS NULL OR desa_id IS NOT NULL);
COMMENT ON COLUMN surat_template.bawaan_id IS 'Versi desa dari template bawaan ini (menggantikannya di desa tersebut); NULL = template biasa.';
