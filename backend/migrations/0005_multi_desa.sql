-- 0005: multi-desa (multi-tenant). Satu instalasi melayani banyak desa; data tiap desa terisolasi.
-- Isolasi berlapis:
--   1. kolom desa_id pada tabel data + unik per desa (NIK, No.KK, nama wilayah)
--   2. FK komposit (desa_id, id) -> mustahil menautkan baris antar desa (FK tidak tunduk pada RLS, jadi ini penting)
--   3. Row Level Security: policy desa_id = current_desa(); desa dipilih per koneksi lewat setting `app.desa_id`
--      (diset aplikasi dari token/header). Tanpa desa terpilih => tidak ada baris yang terlihat.
-- Catatan: RLS hanya berlaku untuk role non-superuser (role runtime `era_app`, dibuat aplikasi saat start).

CREATE EXTENSION IF NOT EXISTS btree_gin;

-- ---------------------------------------------------------------- desa sebagai tenant
ALTER TABLE desa ADD COLUMN aktif boolean NOT NULL DEFAULT true, ADD COLUMN updated_at timestamptz NOT NULL DEFAULT now();

CREATE FUNCTION current_desa() RETURNS int LANGUAGE sql STABLE AS $$ SELECT nullif(current_setting('app.desa_id', true), '')::int $$;
COMMENT ON FUNCTION current_desa IS 'Desa aktif pada sesi/koneksi ini (setting app.desa_id); NULL bila belum dipilih.';

-- pengguna: desa_id NULL = admin platform (lintas desa)
ALTER TABLE users ADD COLUMN desa_id int REFERENCES desa(id);
CREATE INDEX users_desa_idx ON users (desa_id);

-- ---------------------------------------------------------------- kolom desa_id (data lama -> desa 1)
ALTER TABLE wilayah         ADD COLUMN desa_id int NOT NULL DEFAULT 1 REFERENCES desa(id);
ALTER TABLE keluarga        ADD COLUMN desa_id int NOT NULL DEFAULT 1 REFERENCES desa(id);
ALTER TABLE penduduk        ADD COLUMN desa_id int NOT NULL DEFAULT 1 REFERENCES desa(id);
ALTER TABLE penduduk_detail ADD COLUMN desa_id int NOT NULL DEFAULT 1 REFERENCES desa(id);
ALTER TABLE log_penduduk    ADD COLUMN desa_id int NOT NULL DEFAULT 1 REFERENCES desa(id);
ALTER TABLE log_keluarga    ADD COLUMN desa_id int NOT NULL DEFAULT 1 REFERENCES desa(id);
ALTER TABLE audit_log       ADD COLUMN desa_id int REFERENCES desa(id);
UPDATE audit_log SET desa_id = 1 WHERE entitas = 'penduduk';

-- baris baru otomatis memakai desa aktif sesi (aplikasi tidak perlu menyebut desa_id pada INSERT)
ALTER TABLE wilayah         ALTER COLUMN desa_id SET DEFAULT current_desa();
ALTER TABLE keluarga        ALTER COLUMN desa_id SET DEFAULT current_desa();
ALTER TABLE penduduk        ALTER COLUMN desa_id SET DEFAULT current_desa();
ALTER TABLE penduduk_detail ALTER COLUMN desa_id SET DEFAULT current_desa();
ALTER TABLE log_penduduk    ALTER COLUMN desa_id SET DEFAULT current_desa();
ALTER TABLE log_keluarga    ALTER COLUMN desa_id SET DEFAULT current_desa();
ALTER TABLE audit_log       ALTER COLUMN desa_id SET DEFAULT current_desa();

-- ---------------------------------------------------------------- unik per desa
ALTER TABLE penduduk DROP CONSTRAINT penduduk_nik_key;
ALTER TABLE penduduk ADD CONSTRAINT penduduk_desa_nik_key UNIQUE (desa_id, nik);
ALTER TABLE keluarga DROP CONSTRAINT keluarga_no_kk_key;
ALTER TABLE keluarga ADD CONSTRAINT keluarga_desa_nokk_key UNIQUE (desa_id, no_kk);
ALTER TABLE wilayah DROP CONSTRAINT wilayah_parent_id_level_nama_key;
ALTER TABLE wilayah ADD CONSTRAINT wilayah_desa_parent_nama_key UNIQUE NULLS NOT DISTINCT (desa_id, parent_id, level, nama);

-- target FK komposit
ALTER TABLE wilayah  ADD CONSTRAINT wilayah_desa_id_key  UNIQUE (desa_id, id);
ALTER TABLE keluarga ADD CONSTRAINT keluarga_desa_id_key UNIQUE (desa_id, id);
ALTER TABLE penduduk ADD CONSTRAINT penduduk_desa_id_key UNIQUE (desa_id, id);

-- ---------------------------------------------------------------- FK komposit (tidak bisa lintas desa)
ALTER TABLE wilayah DROP CONSTRAINT wilayah_parent_id_fkey, DROP CONSTRAINT wilayah_kepala_penduduk_id_fkey;
ALTER TABLE wilayah
    ADD CONSTRAINT wilayah_parent_fk FOREIGN KEY (desa_id, parent_id) REFERENCES wilayah (desa_id, id),
    ADD CONSTRAINT wilayah_kepala_fk FOREIGN KEY (desa_id, kepala_penduduk_id) REFERENCES penduduk (desa_id, id);

ALTER TABLE keluarga DROP CONSTRAINT keluarga_kepala_penduduk_id_fkey, DROP CONSTRAINT keluarga_wilayah_id_fkey;
ALTER TABLE keluarga
    ADD CONSTRAINT keluarga_kepala_fk  FOREIGN KEY (desa_id, kepala_penduduk_id) REFERENCES penduduk (desa_id, id),
    ADD CONSTRAINT keluarga_wilayah_fk FOREIGN KEY (desa_id, wilayah_id) REFERENCES wilayah (desa_id, id);

ALTER TABLE penduduk DROP CONSTRAINT penduduk_keluarga_id_fkey, DROP CONSTRAINT penduduk_wilayah_id_fkey;
ALTER TABLE penduduk
    ADD CONSTRAINT penduduk_keluarga_fk FOREIGN KEY (desa_id, keluarga_id) REFERENCES keluarga (desa_id, id),
    ADD CONSTRAINT penduduk_wilayah_fk  FOREIGN KEY (desa_id, wilayah_id) REFERENCES wilayah (desa_id, id);

ALTER TABLE penduduk_detail DROP CONSTRAINT penduduk_detail_penduduk_id_fkey;
ALTER TABLE penduduk_detail ADD CONSTRAINT penduduk_detail_penduduk_fk
    FOREIGN KEY (desa_id, penduduk_id) REFERENCES penduduk (desa_id, id) ON DELETE CASCADE;

ALTER TABLE log_penduduk DROP CONSTRAINT log_penduduk_penduduk_id_fkey;
ALTER TABLE log_penduduk ADD CONSTRAINT log_penduduk_penduduk_fk FOREIGN KEY (desa_id, penduduk_id) REFERENCES penduduk (desa_id, id);

ALTER TABLE log_keluarga DROP CONSTRAINT log_keluarga_keluarga_id_fkey, DROP CONSTRAINT log_keluarga_penduduk_id_fkey;
ALTER TABLE log_keluarga
    ADD CONSTRAINT log_keluarga_keluarga_fk FOREIGN KEY (desa_id, keluarga_id) REFERENCES keluarga (desa_id, id) ON DELETE CASCADE,
    ADD CONSTRAINT log_keluarga_penduduk_fk FOREIGN KEY (desa_id, penduduk_id) REFERENCES penduduk (desa_id, id);

-- ---------------------------------------------------------------- indeks berawalan desa_id
DROP INDEX penduduk_nama_trgm_idx, penduduk_nik_trgm_idx, penduduk_hidup_nama_idx, keluarga_wilayah_idx, penduduk_wilayah_idx;
CREATE INDEX penduduk_nama_trgm_idx   ON penduduk USING gin (desa_id, nama gin_trgm_ops);
CREATE INDEX penduduk_nik_trgm_idx    ON penduduk USING gin (desa_id, nik gin_trgm_ops);
CREATE INDEX penduduk_hidup_nama_idx  ON penduduk (desa_id, nama, id) WHERE status_dasar = 'hidup';
CREATE INDEX penduduk_desa_wilayah_idx  ON penduduk (desa_id, wilayah_id);
CREATE INDEX keluarga_desa_wilayah_idx  ON keluarga (desa_id, wilayah_id);
CREATE INDEX wilayah_desa_parent_idx    ON wilayah (desa_id, parent_id);

DROP INDEX log_penduduk_tgl_kode_idx, log_keluarga_tgl_kode_idx;
CREATE INDEX log_penduduk_desa_tgl_idx ON log_penduduk (desa_id, tgl_peristiwa, kode_peristiwa);
CREATE INDEX log_keluarga_desa_tgl_idx ON log_keluarga (desa_id, tgl_peristiwa, kode_peristiwa);
CREATE INDEX audit_log_desa_idx        ON audit_log (desa_id, created_at DESC);

-- ---------------------------------------------------------------- Row Level Security
DO $$
DECLARE t text;
BEGIN
    FOREACH t IN ARRAY ARRAY['wilayah', 'keluarga', 'penduduk', 'penduduk_detail', 'log_penduduk', 'log_keluarga'] LOOP
        EXECUTE format('ALTER TABLE %I ENABLE ROW LEVEL SECURITY', t);
        EXECUTE format('ALTER TABLE %I FORCE ROW LEVEL SECURITY', t);
        EXECUTE format('CREATE POLICY tenant_isolation ON %I USING (desa_id = current_desa()) WITH CHECK (desa_id = current_desa())', t);
    END LOOP;
END $$;
-- audit_log: baris tingkat platform (desa_id NULL) hanya terlihat saat tidak ada desa terpilih
ALTER TABLE audit_log ENABLE ROW LEVEL SECURITY;
ALTER TABLE audit_log FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON audit_log
    USING (desa_id IS NOT DISTINCT FROM current_desa()) WITH CHECK (desa_id IS NOT DISTINCT FROM current_desa());

-- ---------------------------------------------------------------- partisi: SECURITY DEFINER + RLS pada anak partisi
-- Role aplikasi tidak memiliki tabel, jadi pembuatan partisi dilakukan lewat fungsi ini (milik pemilik skema).
-- RLS tanpa policy pada partisi = akses langsung ke partisi ditolak; akses lewat tabel induk tunduk pada policy induk.
CREATE OR REPLACE FUNCTION ensure_year_partitions(parent regclass, from_year int, to_year int) RETURNS void
LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE
    base text := (SELECT relname FROM pg_class WHERE oid = parent);
    y int;
    part regclass;
BEGIN
    IF base NOT IN ('log_penduduk', 'log_keluarga', 'audit_log') THEN
        RAISE EXCEPTION 'tabel % tidak dikelola ensure_year_partitions', base;
    END IF;
    FOR y IN from_year..to_year LOOP
        EXECUTE format('CREATE TABLE IF NOT EXISTS %I PARTITION OF %s FOR VALUES FROM (%L) TO (%L)',
                       base || '_' || y, parent, make_date(y, 1, 1), make_date(y + 1, 1, 1));
    END LOOP;
    FOR part IN SELECT i.inhrelid::regclass FROM pg_inherits i WHERE i.inhparent = parent LOOP
        EXECUTE format('ALTER TABLE %s ENABLE ROW LEVEL SECURITY', part);
    END LOOP;
END $$;
REVOKE ALL ON FUNCTION ensure_year_partitions(regclass, int, int) FROM PUBLIC;

SELECT ensure_year_partitions('log_penduduk', extract(year FROM current_date)::int, extract(year FROM current_date)::int);
SELECT ensure_year_partitions('log_keluarga', extract(year FROM current_date)::int, extract(year FROM current_date)::int);
SELECT ensure_year_partitions('audit_log',    extract(year FROM current_date)::int, extract(year FROM current_date)::int);

-- ---------------------------------------------------------------- admin platform
INSERT INTO grup (nama) VALUES ('Super Admin');
INSERT INTO modul (slug, nama, url, ikon, urut) VALUES ('desa', 'Desa', '/desa', 'fa-city', 0);
INSERT INTO grup_akses (grup_id, modul_id, level) SELECT (SELECT id FROM grup WHERE nama = 'Super Admin'), id, 3 FROM modul;
-- pengguna yang sudah ada (tahap dev) menjadi admin platform; pengguna desa dibuat lewat modul Desa
UPDATE users SET grup_id = (SELECT id FROM grup WHERE nama = 'Super Admin'), desa_id = NULL;

COMMENT ON COLUMN penduduk.desa_id IS 'Tenant. Terisi otomatis dari desa aktif sesi; dilindungi RLS + FK komposit (desa_id,id).';
COMMENT ON COLUMN users.desa_id IS 'Desa pengguna; NULL = admin platform yang boleh memilih desa mana pun (header X-Desa-ID).';
