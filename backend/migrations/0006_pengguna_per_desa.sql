-- 0006: pengguna & grup per desa.
--  * grup.desa_id: NULL = grup bawaan sistem (dipakai semua desa, hanya-baca bagi admin desa); terisi = grup khusus satu desa
--  * grup.platform / modul.platform: khusus admin platform (Super Admin, modul Desa) -> tidak bisa diberikan ke pengguna desa
--  * trigger menjaga konsistensi: pengguna hanya boleh memakai grup bawaan atau grup desanya sendiri

ALTER TABLE grup ADD COLUMN desa_id int REFERENCES desa(id) ON DELETE CASCADE;
ALTER TABLE grup ADD COLUMN platform boolean NOT NULL DEFAULT false;
UPDATE grup SET platform = true WHERE nama = 'Super Admin';
ALTER TABLE grup DROP CONSTRAINT grup_nama_key;
ALTER TABLE grup ADD CONSTRAINT grup_desa_nama_key UNIQUE NULLS NOT DISTINCT (desa_id, nama);
CREATE INDEX grup_desa_idx ON grup (desa_id);

ALTER TABLE modul ADD COLUMN platform boolean NOT NULL DEFAULT false;
UPDATE modul SET platform = true WHERE slug = 'desa';

-- grup khusus desa tidak boleh bersifat platform
ALTER TABLE grup ADD CONSTRAINT grup_platform_global_chk CHECK (NOT (platform AND desa_id IS NOT NULL));
-- hak akses grup platform-only modul hanya untuk grup platform
CREATE FUNCTION grup_akses_platform_guard() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF NEW.level > 0
       AND EXISTS (SELECT 1 FROM modul m WHERE m.id = NEW.modul_id AND m.platform)
       AND NOT EXISTS (SELECT 1 FROM grup g WHERE g.id = NEW.grup_id AND g.platform) THEN
        RAISE EXCEPTION 'modul platform hanya untuk grup platform' USING ERRCODE = '23514';
    END IF;
    RETURN NEW;
END $$;
CREATE TRIGGER grup_akses_platform_guard BEFORE INSERT OR UPDATE ON grup_akses FOR EACH ROW EXECUTE FUNCTION grup_akses_platform_guard();

CREATE FUNCTION users_grup_scope_guard() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE g grup%ROWTYPE;
BEGIN
    SELECT * INTO g FROM grup WHERE id = NEW.grup_id;
    IF g.platform AND NEW.desa_id IS NOT NULL THEN
        RAISE EXCEPTION 'grup platform hanya untuk admin platform' USING ERRCODE = '23514';
    END IF;
    IF g.desa_id IS NOT NULL AND g.desa_id IS DISTINCT FROM NEW.desa_id THEN
        RAISE EXCEPTION 'grup milik desa lain' USING ERRCODE = '23514';
    END IF;
    RETURN NEW;
END $$;
CREATE TRIGGER users_grup_scope_guard BEFORE INSERT OR UPDATE OF grup_id, desa_id ON users FOR EACH ROW EXECUTE FUNCTION users_grup_scope_guard();

CREATE INDEX users_grup_idx ON users (grup_id);

COMMENT ON COLUMN grup.desa_id IS 'NULL = grup bawaan sistem; terisi = grup khusus desa tsb (dikelola admin desa).';
COMMENT ON COLUMN grup.platform IS 'Grup admin platform (tidak bisa diberikan ke pengguna desa).';
COMMENT ON COLUMN modul.platform IS 'Modul khusus admin platform (mis. Desa); tidak tampil di editor hak akses desa.';
