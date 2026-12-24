-- 0018: zona waktu per desa (WIB/WITA/WIT).
-- Tanggal "hari ini" (tanggal peristiwa, tanggal lapor, nomor surat, tahun laporan) mengikuti zona desa, bukan UTC:
-- sebelumnya peristiwa yang dicatat jam 00:00-07:00 WIB tercatat sehari lebih awal.
-- Sesi database untuk request desa memakai zona ini (SET TimeZone), sehingga current_date/age() pada laporan ikut benar.

ALTER TABLE desa ADD COLUMN zona_waktu text NOT NULL DEFAULT 'Asia/Jakarta'
    CHECK (zona_waktu IN ('Asia/Jakarta', 'Asia/Makassar', 'Asia/Jayapura'));

COMMENT ON COLUMN desa.zona_waktu IS 'Zona waktu desa: Asia/Jakarta (WIB), Asia/Makassar (WITA), Asia/Jayapura (WIT). Menentukan tanggal "hari ini".';
