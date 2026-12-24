-- 0004: skema siap data besar & mudah dirawat.
--  * penduduk dipecah: `penduduk` (kolom inti, sering dibaca) + `penduduk_detail` (1:1, jarang dibaca) -> baris inti ramping
--  * tabel log yang terus bertambah dipartisi per tahun (mudah arsip/hapus partisi lama, indeks kecil)
--  * indeks trigram untuk pencarian nama/NIK, indeks parsial penduduk hidup, constraint integritas (satu kepala per KK)
--  * fungsi ensure_year_partitions() dipanggil aplikasi berkala untuk menyiapkan partisi tahun mendatang

CREATE EXTENSION IF NOT EXISTS pg_trgm;

-- ---------------------------------------------------------------- penduduk_detail
CREATE TABLE penduduk_detail (
    penduduk_id bigint PRIMARY KEY REFERENCES penduduk(id) ON DELETE CASCADE,
    waktu_lahir text, suku text, bahasa text, pendidikan_sedang smallint, golongan_darah smallint,
    nik_ayah text CHECK (nik_ayah IS NULL OR nik_ayah ~ '^[0-9]{16}$'), nama_ayah text,
    nik_ibu  text CHECK (nik_ibu  IS NULL OR nik_ibu  ~ '^[0-9]{16}$'), nama_ibu text,
    telepon text, email text, alamat_sebelumnya text,
    cacat smallint, sakit_menahun smallint, cara_kb smallint, hamil boolean NOT NULL DEFAULT false,
    ktp_el smallint, akta_lahir text, akta_perkawinan text, tanggal_perkawinan date,
    akta_perceraian text, tanggal_perceraian date, dokumen_paspor text, tanggal_akhir_paspor date, dokumen_kitas text,
    asuransi smallint, no_asuransi text, bpjs_ketenagakerjaan text,
    tempat_dilahirkan smallint, jenis_kelahiran smallint, kelahiran_anak_ke smallint, penolong_kelahiran smallint,
    berat_lahir integer, panjang_lahir integer,
    pekerja_migran boolean NOT NULL DEFAULT false, keterangan text
);

INSERT INTO penduduk_detail (penduduk_id, waktu_lahir, suku, bahasa, pendidikan_sedang, golongan_darah, nik_ayah, nama_ayah, nik_ibu, nama_ibu,
    telepon, email, alamat_sebelumnya, cacat, sakit_menahun, cara_kb, hamil, ktp_el, akta_lahir, akta_perkawinan, tanggal_perkawinan,
    akta_perceraian, tanggal_perceraian, dokumen_paspor, tanggal_akhir_paspor, dokumen_kitas, asuransi, no_asuransi, bpjs_ketenagakerjaan,
    tempat_dilahirkan, jenis_kelahiran, kelahiran_anak_ke, penolong_kelahiran, berat_lahir, panjang_lahir, pekerja_migran, keterangan)
SELECT id, waktu_lahir, suku, bahasa, pendidikan_sedang, golongan_darah, nik_ayah, nama_ayah, nik_ibu, nama_ibu,
    telepon, email, alamat_sebelumnya, cacat, sakit_menahun, cara_kb, hamil, ktp_el, akta_lahir, akta_perkawinan, tanggal_perkawinan,
    akta_perceraian, tanggal_perceraian, dokumen_paspor, tanggal_akhir_paspor, dokumen_kitas, asuransi, no_asuransi, bpjs_ketenagakerjaan,
    tempat_dilahirkan, jenis_kelahiran, kelahiran_anak_ke, penolong_kelahiran, berat_lahir, panjang_lahir, pekerja_migran, keterangan
FROM penduduk;

ALTER TABLE penduduk
    DROP COLUMN waktu_lahir, DROP COLUMN suku, DROP COLUMN bahasa, DROP COLUMN pendidikan_sedang, DROP COLUMN golongan_darah,
    DROP COLUMN nik_ayah, DROP COLUMN nama_ayah, DROP COLUMN nik_ibu, DROP COLUMN nama_ibu,
    DROP COLUMN telepon, DROP COLUMN email, DROP COLUMN alamat_sebelumnya, DROP COLUMN cacat, DROP COLUMN sakit_menahun,
    DROP COLUMN cara_kb, DROP COLUMN hamil, DROP COLUMN ktp_el, DROP COLUMN akta_lahir, DROP COLUMN akta_perkawinan,
    DROP COLUMN tanggal_perkawinan, DROP COLUMN akta_perceraian, DROP COLUMN tanggal_perceraian, DROP COLUMN dokumen_paspor,
    DROP COLUMN tanggal_akhir_paspor, DROP COLUMN dokumen_kitas, DROP COLUMN asuransi, DROP COLUMN no_asuransi,
    DROP COLUMN bpjs_ketenagakerjaan, DROP COLUMN tempat_dilahirkan, DROP COLUMN jenis_kelahiran, DROP COLUMN kelahiran_anak_ke,
    DROP COLUMN penolong_kelahiran, DROP COLUMN berat_lahir, DROP COLUMN panjang_lahir, DROP COLUMN pekerja_migran, DROP COLUMN keterangan;

-- ---------------------------------------------------------------- integritas & indeks penduduk/keluarga
-- char(n) memakai padding & tidak didukung indeks trigram; gunakan text + CHECK 16 digit (CHECK dari 0001 tetap berlaku).
ALTER TABLE penduduk ALTER COLUMN nik TYPE text;
ALTER TABLE keluarga ALTER COLUMN no_kk TYPE text;
ALTER TABLE penduduk ADD CONSTRAINT penduduk_hubungan_chk CHECK (hubungan_keluarga IS NULL OR hubungan_keluarga BETWEEN 1 AND 11);
ALTER TABLE penduduk ADD CONSTRAINT penduduk_keluarga_hubungan_chk CHECK ((keluarga_id IS NULL) = (hubungan_keluarga IS NULL));
-- tepat satu kepala keluarga per KK (dijamin database, bukan hanya aplikasi)
CREATE UNIQUE INDEX penduduk_kepala_uq ON penduduk (keluarga_id) WHERE hubungan_keluarga = 1;

DROP INDEX IF EXISTS penduduk_nama_idx;
CREATE INDEX penduduk_nama_trgm_idx ON penduduk USING gin (nama gin_trgm_ops);   -- ILIKE '%...%'
CREATE INDEX penduduk_nik_trgm_idx  ON penduduk USING gin (nik gin_trgm_ops);    -- pencarian sebagian NIK
CREATE INDEX penduduk_hidup_nama_idx ON penduduk (nama, id) WHERE status_dasar = 'hidup';  -- daftar default berurutan tanpa sort
CREATE INDEX keluarga_wilayah_idx ON keluarga (wilayah_id);
CREATE INDEX keluarga_kepala_idx ON keluarga (kepala_penduduk_id);

-- baris penduduk sering diubah: sisakan ruang agar HOT update, vacuum lebih sering pada tabel besar
ALTER TABLE penduduk SET (fillfactor = 90, autovacuum_vacuum_scale_factor = 0.02, autovacuum_analyze_scale_factor = 0.01);
ALTER TABLE penduduk_detail SET (fillfactor = 90);

-- ---------------------------------------------------------------- fungsi partisi tahunan
CREATE OR REPLACE FUNCTION ensure_year_partitions(parent regclass, from_year int, to_year int) RETURNS void
LANGUAGE plpgsql AS $$
DECLARE
    base text := (SELECT relname FROM pg_class WHERE oid = parent);
    y int;
BEGIN
    FOR y IN from_year..to_year LOOP
        EXECUTE format('CREATE TABLE IF NOT EXISTS %I PARTITION OF %s FOR VALUES FROM (%L) TO (%L)',
                       base || '_' || y, parent, make_date(y, 1, 1), make_date(y + 1, 1, 1));
    END LOOP;
END $$;
COMMENT ON FUNCTION ensure_year_partitions IS 'Membuat partisi tahunan untuk tabel log yang dipartisi RANGE; aman dipanggil berulang.';

-- ---------------------------------------------------------------- log_penduduk (partisi per tgl_peristiwa)
CREATE TEMP TABLE _lp ON COMMIT DROP AS SELECT * FROM log_penduduk;
CREATE TEMP TABLE _lk ON COMMIT DROP AS SELECT * FROM log_keluarga;
CREATE TEMP TABLE _al ON COMMIT DROP AS SELECT * FROM audit_log;
DROP TABLE log_keluarga;
DROP TABLE log_penduduk;
DROP TABLE audit_log;

CREATE SEQUENCE log_penduduk_id_seq;
CREATE TABLE log_penduduk (
    id bigint NOT NULL DEFAULT nextval('log_penduduk_id_seq'),
    penduduk_id bigint NOT NULL REFERENCES penduduk(id),
    kode_peristiwa smallint NOT NULL CHECK (kode_peristiwa BETWEEN 1 AND 6),
    tgl_peristiwa date NOT NULL,
    tgl_lapor date NOT NULL DEFAULT current_date,
    no_kk text,
    detail jsonb NOT NULL DEFAULT '{}',
    catatan text,
    created_by bigint REFERENCES users(id),
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (id, tgl_peristiwa),
    UNIQUE (penduduk_id, kode_peristiwa, tgl_peristiwa)
) PARTITION BY RANGE (tgl_peristiwa);
ALTER SEQUENCE log_penduduk_id_seq OWNED BY log_penduduk.id;
CREATE INDEX log_penduduk_tgl_kode_idx ON log_penduduk (tgl_peristiwa, kode_peristiwa);
CREATE TABLE log_penduduk_pre2020 PARTITION OF log_penduduk FOR VALUES FROM (MINVALUE) TO ('2020-01-01');
CREATE TABLE log_penduduk_default PARTITION OF log_penduduk DEFAULT;
SELECT ensure_year_partitions('log_penduduk', 2020, extract(year FROM current_date)::int + 2);
INSERT INTO log_penduduk SELECT * FROM _lp;
SELECT setval('log_penduduk_id_seq', coalesce((SELECT max(id) FROM _lp), 0) + 1, false);

-- ---------------------------------------------------------------- log_keluarga (partisi per tgl_peristiwa)
CREATE SEQUENCE log_keluarga_id_seq;
CREATE TABLE log_keluarga (
    id bigint NOT NULL DEFAULT nextval('log_keluarga_id_seq'),
    keluarga_id bigint NOT NULL REFERENCES keluarga(id) ON DELETE CASCADE,
    kode_peristiwa smallint NOT NULL,
    tgl_peristiwa date NOT NULL,
    penduduk_id bigint REFERENCES penduduk(id),
    log_penduduk_id bigint,  -- referensi lunak (log_penduduk dipartisi, tidak bisa di-FK dengan id saja)
    created_by bigint REFERENCES users(id),
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (id, tgl_peristiwa)
) PARTITION BY RANGE (tgl_peristiwa);
ALTER SEQUENCE log_keluarga_id_seq OWNED BY log_keluarga.id;
CREATE INDEX log_keluarga_keluarga_idx ON log_keluarga (keluarga_id);
CREATE INDEX log_keluarga_logp_idx ON log_keluarga (log_penduduk_id) WHERE log_penduduk_id IS NOT NULL;
CREATE INDEX log_keluarga_tgl_kode_idx ON log_keluarga (tgl_peristiwa, kode_peristiwa);
CREATE TABLE log_keluarga_pre2020 PARTITION OF log_keluarga FOR VALUES FROM (MINVALUE) TO ('2020-01-01');
CREATE TABLE log_keluarga_default PARTITION OF log_keluarga DEFAULT;
SELECT ensure_year_partitions('log_keluarga', 2020, extract(year FROM current_date)::int + 2);
INSERT INTO log_keluarga SELECT id, keluarga_id, kode_peristiwa, tgl_peristiwa::date, penduduk_id, log_penduduk_id, created_by, created_at FROM _lk;
SELECT setval('log_keluarga_id_seq', coalesce((SELECT max(id) FROM _lk), 0) + 1, false);

-- ---------------------------------------------------------------- audit_log (partisi per created_at)
CREATE SEQUENCE audit_log_id_seq;
CREATE TABLE audit_log (
    id bigint NOT NULL DEFAULT nextval('audit_log_id_seq'),
    user_id bigint REFERENCES users(id),
    aksi text NOT NULL,
    entitas text NOT NULL,
    entitas_id text,
    data jsonb,
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (id, created_at)
) PARTITION BY RANGE (created_at);
ALTER SEQUENCE audit_log_id_seq OWNED BY audit_log.id;
CREATE INDEX audit_log_entitas_idx ON audit_log (entitas, entitas_id, created_at DESC);
CREATE TABLE audit_log_pre2020 PARTITION OF audit_log FOR VALUES FROM (MINVALUE) TO ('2020-01-01');
CREATE TABLE audit_log_default PARTITION OF audit_log DEFAULT;
SELECT ensure_year_partitions('audit_log', 2020, extract(year FROM current_date)::int + 2);
INSERT INTO audit_log SELECT id, user_id, aksi, entitas, entitas_id, data, created_at FROM _al;
SELECT setval('audit_log_id_seq', coalesce((SELECT max(id) FROM _al), 0) + 1, false);

-- ---------------------------------------------------------------- dokumentasi skema (terlihat di \d+ dan alat DB)
COMMENT ON TABLE penduduk IS 'Data inti penduduk (identitas, relasi keluarga/wilayah, status). Detail ada di penduduk_detail. Tidak pernah dihapus: peristiwa mengubah status_dasar dan menulis log_penduduk.';
COMMENT ON TABLE penduduk_detail IS 'Detail 1:1 penduduk (kesehatan, dokumen, orang tua, kelahiran, kontak). Dipisah agar baris inti ramping.';
COMMENT ON TABLE keluarga IS 'Kartu Keluarga. Anggota = penduduk.keluarga_id; kepala = hubungan_keluarga 1 (unik per KK).';
COMMENT ON TABLE wilayah IS 'Hirarki dusun(1) > RW(2) > RT(3).';
COMMENT ON TABLE log_penduduk IS 'Log peristiwa kependudukan, append-only, dipartisi per tahun (tgl_peristiwa). Arsip: DETACH PARTITION tahun lama.';
COMMENT ON TABLE log_keluarga IS 'Log peristiwa keluarga, dipartisi per tahun.';
COMMENT ON TABLE audit_log IS 'Jejak audit perubahan data (snapshot lama), dipartisi per tahun (created_at).';
COMMENT ON COLUMN penduduk.status_dasar IS 'hidup|mati|pindah|hilang|pergi|tidak_valid; diubah hanya lewat modul mutasi.';
COMMENT ON COLUMN penduduk.hubungan_keluarga IS 'SHDK: 1 kepala, 2 suami, 3 istri, 4 anak, 5 menantu, 6 cucu, 7 orangtua, 8 mertua, 9 famili lain, 10 pembantu, 11 lainnya.';
COMMENT ON COLUMN log_penduduk.kode_peristiwa IS '1 lahir, 2 mati, 3 pindah keluar, 4 hilang, 5 pindah masuk, 6 tidak tetap pergi.';
