-- 0020: master data referensi yang dinamis (dikelola Administrator platform) + permohonan penambahan dari desa.
-- Kode baku 1..n yang lama dipertahankan persis (data penduduk tidak berubah); tambahan mengambil kode berikutnya.
-- Kelompok yang tidak ada di tabel ini (status_kawin, warga_negara, pekerjaan) tetap memakai daftar baku di aplikasi.
-- Tabel bersifat global (tidak per desa): nilai yang sama berlaku untuk semua desa.

CREATE TABLE master_data (
    kelompok   text NOT NULL CHECK (kelompok ~ '^[a-z_]{2,40}$'),
    kode       smallint NOT NULL CHECK (kode BETWEEN 1 AND 32000),
    nama_id    text NOT NULL CHECK (char_length(nama_id) BETWEEN 1 AND 120),
    nama_en    text NOT NULL CHECK (char_length(nama_en) BETWEEN 1 AND 120),
    aktif      boolean NOT NULL DEFAULT true,   -- nonaktif = tidak bisa dipilih lagi, data lama tetap terbaca
    urut       int NOT NULL DEFAULT 0,
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (kelompok, kode)
);
COMMENT ON TABLE master_data IS 'Master data referensi penduduk (kelompok+kode). Kode dipakai pada kolom smallint penduduk/penduduk_detail.';

INSERT INTO master_data (kelompok, kode, nama_id, nama_en, urut) VALUES
    ('agama', 1, 'Islam', 'Islam', 1),
    ('agama', 2, 'Kristen', 'Protestant', 2),
    ('agama', 3, 'Katolik', 'Catholic', 3),
    ('agama', 4, 'Hindu', 'Hindu', 4),
    ('agama', 5, 'Buddha', 'Buddhist', 5),
    ('agama', 6, 'Khonghucu', 'Confucian', 6),
    ('agama', 7, 'Kepercayaan terhadap Tuhan YME', 'Belief in One Almighty God', 7),
    ('pendidikan', 1, 'Tidak / belum sekolah', 'No / not yet in school', 1),
    ('pendidikan', 2, 'Belum tamat SD/sederajat', 'Elementary, not completed', 2),
    ('pendidikan', 3, 'Tamat SD/sederajat', 'Elementary school', 3),
    ('pendidikan', 4, 'SLTP/sederajat', 'Junior high school', 4),
    ('pendidikan', 5, 'SLTA/sederajat', 'Senior high school', 5),
    ('pendidikan', 6, 'Diploma I/II', 'Diploma I/II', 6),
    ('pendidikan', 7, 'Akademi/Diploma III/Sarjana Muda', 'Academy / Diploma III', 7),
    ('pendidikan', 8, 'Diploma IV/Strata I', 'Diploma IV / Bachelor''s', 8),
    ('pendidikan', 9, 'Strata II', 'Master''s', 9),
    ('pendidikan', 10, 'Strata III', 'Doctorate', 10),
    ('golongan_darah', 1, 'A', 'A', 1),
    ('golongan_darah', 2, 'B', 'B', 2),
    ('golongan_darah', 3, 'AB', 'AB', 3),
    ('golongan_darah', 4, 'O', 'O', 4),
    ('golongan_darah', 5, 'A+', 'A+', 5),
    ('golongan_darah', 6, 'A-', 'A-', 6),
    ('golongan_darah', 7, 'B+', 'B+', 7),
    ('golongan_darah', 8, 'B-', 'B-', 8),
    ('golongan_darah', 9, 'AB+', 'AB+', 9),
    ('golongan_darah', 10, 'AB-', 'AB-', 10),
    ('golongan_darah', 11, 'O+', 'O+', 11),
    ('golongan_darah', 12, 'O-', 'O-', 12),
    ('golongan_darah', 13, 'Tidak tahu', 'Unknown', 13),
    ('cacat', 1, 'Cacat fisik', 'Physical disability', 1),
    ('cacat', 2, 'Cacat netra/buta', 'Blind / visually impaired', 2),
    ('cacat', 3, 'Cacat rungu/wicara', 'Deaf / speech impaired', 3),
    ('cacat', 4, 'Cacat mental/jiwa', 'Mental disability', 4),
    ('cacat', 5, 'Cacat fisik dan mental', 'Physical and mental disability', 5),
    ('cacat', 6, 'Cacat lainnya', 'Other disability', 6),
    ('cacat', 7, 'Tidak cacat', 'No disability', 7),
    ('sakit_menahun', 1, 'Jantung', 'Heart disease', 1),
    ('sakit_menahun', 2, 'Diabetes', 'Diabetes', 2),
    ('sakit_menahun', 3, 'Hipertensi', 'Hypertension', 3),
    ('sakit_menahun', 4, 'Stroke', 'Stroke', 4),
    ('sakit_menahun', 5, 'Asma', 'Asthma', 5),
    ('sakit_menahun', 6, 'TBC', 'Tuberculosis', 6),
    ('sakit_menahun', 7, 'Kanker', 'Cancer', 7),
    ('sakit_menahun', 8, 'Gagal ginjal', 'Kidney failure', 8),
    ('sakit_menahun', 9, 'Lainnya', 'Other', 9),
    ('sakit_menahun', 10, 'Tidak ada / tidak sakit', 'None', 10),
    ('cara_kb', 1, 'Pil', 'Pill', 1),
    ('cara_kb', 2, 'IUD/spiral', 'IUD', 2),
    ('cara_kb', 3, 'Suntik', 'Injection', 3),
    ('cara_kb', 4, 'Susuk/implan', 'Implant', 4),
    ('cara_kb', 5, 'Kondom', 'Condom', 5),
    ('cara_kb', 6, 'MOW/tubektomi', 'Female sterilization', 6),
    ('cara_kb', 7, 'MOP/vasektomi', 'Vasectomy', 7),
    ('cara_kb', 8, 'Lainnya', 'Other', 8),
    ('cara_kb', 9, 'Tidak ber-KB', 'No contraception', 9),
    ('asuransi', 1, 'Tidak / belum punya', 'None', 1),
    ('asuransi', 2, 'BPJS Kesehatan (PBI)', 'BPJS Health (subsidized)', 2),
    ('asuransi', 3, 'BPJS Kesehatan (non-PBI)', 'BPJS Health (non-subsidized)', 3),
    ('asuransi', 4, 'Asuransi swasta', 'Private insurance', 4),
    ('asuransi', 5, 'Lainnya', 'Other', 5),
    ('tempat_dilahirkan', 1, 'RS/RB', 'Hospital / maternity clinic', 1),
    ('tempat_dilahirkan', 2, 'Puskesmas', 'Community health center', 2),
    ('tempat_dilahirkan', 3, 'Polindes', 'Village birthing post', 3),
    ('tempat_dilahirkan', 4, 'Rumah', 'Home', 4),
    ('tempat_dilahirkan', 5, 'Lainnya', 'Other', 5),
    ('jenis_kelahiran', 1, 'Tunggal', 'Single', 1),
    ('jenis_kelahiran', 2, 'Kembar 2', 'Twins', 2),
    ('jenis_kelahiran', 3, 'Kembar 3', 'Triplets', 3),
    ('jenis_kelahiran', 4, 'Kembar 4', 'Quadruplets', 4),
    ('penolong_kelahiran', 1, 'Dokter', 'Doctor', 1),
    ('penolong_kelahiran', 2, 'Bidan/perawat', 'Midwife / nurse', 2),
    ('penolong_kelahiran', 3, 'Dukun', 'Traditional birth attendant', 3),
    ('penolong_kelahiran', 4, 'Lainnya', 'Other', 4),
    ('ktp_el', 1, 'Belum wajib', 'Not yet required', 1),
    ('ktp_el', 2, 'Belum rekam', 'Not yet recorded', 2),
    ('ktp_el', 3, 'Sudah rekam', 'Recorded', 3),
    ('ktp_el', 4, 'Sudah dicetak', 'Card printed', 4);

-- Permohonan desa kepada Administrator platform untuk menambah pilihan master data.
CREATE TABLE master_permohonan (
    id              bigserial PRIMARY KEY,
    desa_id         int NOT NULL REFERENCES desa(id),
    kelompok        text NOT NULL CHECK (kelompok ~ '^[a-z_]{2,40}$'),
    nama            text NOT NULL CHECK (char_length(nama) BETWEEN 2 AND 120),
    catatan         text CHECK (catatan IS NULL OR char_length(catatan) <= 500),
    status          text NOT NULL DEFAULT 'menunggu' CHECK (status IN ('menunggu', 'selesai', 'ditolak')),
    alasan          text CHECK (alasan IS NULL OR char_length(alasan) <= 300),
    kode            smallint,                                  -- terisi bila dikabulkan dengan menambah pilihan
    diajukan_oleh   bigint REFERENCES users(id),
    diputuskan_oleh bigint REFERENCES users(id),
    diputuskan_at   timestamptz,
    created_at      timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX master_permohonan_idx ON master_permohonan (status, id DESC);
CREATE INDEX master_permohonan_desa_idx ON master_permohonan (desa_id, id DESC);

-- Modul "Master Data": Administrator platform (Super Admin) mengelola; Administrator desa hanya mengajukan permohonan (level 2).
INSERT INTO modul (slug, nama, url, ikon, urut)
SELECT 'master', 'Master Data', '/master-data', 'fa-database', coalesce(max(urut), 0) + 1 FROM modul;

INSERT INTO grup_akses (grup_id, modul_id, level)
SELECT g.id, m.id, CASE WHEN g.nama = 'Super Admin' THEN 3 ELSE 2 END FROM grup g CROSS JOIN modul m
WHERE g.nama IN ('Administrator', 'Super Admin') AND m.slug = 'master'
ON CONFLICT DO NOTHING;
