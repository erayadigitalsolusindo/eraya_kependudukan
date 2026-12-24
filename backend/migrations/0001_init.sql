-- Identitas desa/kelurahan
CREATE TABLE desa (
    id            serial PRIMARY KEY,
    nama_desa     text NOT NULL,
    kode_desa     text UNIQUE,
    kecamatan     text, kabupaten text, provinsi text,
    alamat_kantor text, telepon text, email text,
    created_at    timestamptz NOT NULL DEFAULT now()
);

-- Pengguna & hak akses (modul x level: 0 tidak, 1 baca, 2 ubah, 3 hapus)
CREATE TABLE grup (id serial PRIMARY KEY, nama text NOT NULL UNIQUE);
CREATE TABLE modul (
    id serial PRIMARY KEY, slug text NOT NULL UNIQUE, nama text NOT NULL,
    url text, ikon text, parent_id int REFERENCES modul(id), urut int NOT NULL DEFAULT 0, aktif boolean NOT NULL DEFAULT true
);
CREATE TABLE grup_akses (
    grup_id int NOT NULL REFERENCES grup(id) ON DELETE CASCADE,
    modul_id int NOT NULL REFERENCES modul(id) ON DELETE CASCADE,
    level smallint NOT NULL DEFAULT 0 CHECK (level BETWEEN 0 AND 3),
    PRIMARY KEY (grup_id, modul_id)
);
CREATE TABLE users (
    id bigserial PRIMARY KEY, username text NOT NULL UNIQUE, password_hash text NOT NULL,
    nama text NOT NULL, email text UNIQUE, grup_id int NOT NULL REFERENCES grup(id),
    aktif boolean NOT NULL DEFAULT true, last_login timestamptz, created_at timestamptz NOT NULL DEFAULT now()
);

-- Wilayah hierarkis: dusun(1) > rw(2) > rt(3)
CREATE TABLE wilayah (
    id serial PRIMARY KEY, parent_id int REFERENCES wilayah(id),
    level smallint NOT NULL CHECK (level BETWEEN 1 AND 3), nama text NOT NULL,
    kepala_penduduk_id bigint, urut int NOT NULL DEFAULT 0,
    UNIQUE NULLS NOT DISTINCT (parent_id, level, nama)
);

CREATE TYPE jenis_kelamin AS ENUM ('L','P');
CREATE TYPE status_dasar AS ENUM ('hidup','mati','pindah','hilang','pergi','tidak_valid');
CREATE TYPE status_tinggal AS ENUM ('tetap','sementara');

CREATE TABLE keluarga (
    id bigserial PRIMARY KEY, no_kk char(16) NOT NULL UNIQUE CHECK (no_kk ~ '^[0-9]{16}$'),
    kepala_penduduk_id bigint, wilayah_id int NOT NULL REFERENCES wilayah(id),
    alamat text, tgl_cetak_kk date, created_at timestamptz NOT NULL DEFAULT now(), updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE penduduk (
    id bigserial PRIMARY KEY,
    nik char(16) NOT NULL UNIQUE CHECK (nik ~ '^[0-9]{16}$'),
    nama text NOT NULL, jenis_kelamin jenis_kelamin NOT NULL,
    tempat_lahir text, tanggal_lahir date NOT NULL,
    keluarga_id bigint REFERENCES keluarga(id), hubungan_keluarga smallint, -- SHDK, 1 = kepala
    wilayah_id int REFERENCES wilayah(id),
    agama smallint, pendidikan smallint, pekerjaan smallint, status_kawin smallint, golongan_darah smallint,
    nama_ayah text, nama_ibu text, telepon text, alamat text,
    status_dasar status_dasar NOT NULL DEFAULT 'hidup',
    status_tinggal status_tinggal NOT NULL DEFAULT 'tetap',
    created_by bigint REFERENCES users(id), created_at timestamptz NOT NULL DEFAULT now(), updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX penduduk_nama_idx ON penduduk (lower(nama));
CREATE INDEX penduduk_keluarga_idx ON penduduk (keluarga_id);
CREATE INDEX penduduk_wilayah_idx ON penduduk (wilayah_id);
ALTER TABLE keluarga ADD FOREIGN KEY (kepala_penduduk_id) REFERENCES penduduk(id);
ALTER TABLE wilayah  ADD FOREIGN KEY (kepala_penduduk_id) REFERENCES penduduk(id);

-- Log peristiwa (1 lahir, 2 mati, 3 pindah keluar, 4 hilang, 5 pindah masuk, 6 tidak tetap pergi)
CREATE TABLE log_penduduk (
    id bigserial PRIMARY KEY, penduduk_id bigint NOT NULL REFERENCES penduduk(id),
    kode_peristiwa smallint NOT NULL CHECK (kode_peristiwa BETWEEN 1 AND 6),
    tgl_peristiwa date NOT NULL, tgl_lapor date NOT NULL DEFAULT current_date,
    no_kk char(16), detail jsonb NOT NULL DEFAULT '{}', catatan text,
    created_by bigint REFERENCES users(id), created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (penduduk_id, kode_peristiwa, tgl_peristiwa)
);
CREATE TABLE log_keluarga (
    id bigserial PRIMARY KEY, keluarga_id bigint NOT NULL REFERENCES keluarga(id),
    kode_peristiwa smallint NOT NULL, tgl_peristiwa date NOT NULL, penduduk_id bigint REFERENCES penduduk(id),
    log_penduduk_id bigint REFERENCES log_penduduk(id), created_by bigint REFERENCES users(id), created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE audit_log (
    id bigserial PRIMARY KEY, user_id bigint REFERENCES users(id), aksi text NOT NULL, entitas text NOT NULL,
    entitas_id text, data jsonb, created_at timestamptz NOT NULL DEFAULT now()
);

-- Seed awal
INSERT INTO grup(nama) VALUES ('Administrator'),('Operator');
INSERT INTO modul(slug,nama,url,ikon,urut) VALUES
 ('beranda','Beranda','/','fa-home',1),
 ('wilayah','Wilayah Administratif','/wilayah','fa-map',2),
 ('penduduk','Penduduk','/penduduk','fa-users',3),
 ('keluarga','Keluarga','/keluarga','fa-id-card',4),
 ('mutasi','Mutasi / Log Penduduk','/mutasi','fa-exchange-alt',5),
 ('surat','Layanan Surat','/surat','fa-envelope',6),
 ('laporan','Laporan','/laporan','fa-chart-bar',7),
 ('pengguna','Pengguna','/pengguna','fa-user-cog',8);
INSERT INTO grup_akses(grup_id,modul_id,level) SELECT 1, id, 3 FROM modul;
INSERT INTO grup_akses(grup_id,modul_id,level) SELECT 2, id, 2 FROM modul WHERE slug IN ('beranda','wilayah','penduduk','keluarga','mutasi','surat','laporan');
INSERT INTO desa(nama_desa) VALUES ('Desa Contoh');
