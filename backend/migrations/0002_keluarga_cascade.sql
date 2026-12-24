-- Log keluarga ikut terhapus bila keluarga (kosong) dihapus
ALTER TABLE log_keluarga DROP CONSTRAINT log_keluarga_keluarga_id_fkey;
ALTER TABLE log_keluarga ADD CONSTRAINT log_keluarga_keluarga_id_fkey
    FOREIGN KEY (keluarga_id) REFERENCES keluarga(id) ON DELETE CASCADE;
