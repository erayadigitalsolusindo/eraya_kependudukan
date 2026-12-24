-- 0015: jejak audit yang bisa dibaca.
-- (1) log_keluarga mendapat `detail` (mis. {"dari":3,"ke":4} untuk perubahan hubungan / kepala / wilayah / No. KK).
-- (2) modul "Jejak Audit" (hanya baca) untuk melihat audit_log; hak awal: grup yang bisa mengelola pengguna.

ALTER TABLE log_keluarga ADD COLUMN detail jsonb NOT NULL DEFAULT '{}';
COMMENT ON COLUMN log_keluarga.detail IS 'Rincian peristiwa keluarga, mis. nilai lama/baru ({"dari":..,"ke":..}).';

-- Penelusuran per pengguna & per aksi pada layar Jejak Audit.
CREATE INDEX audit_log_desa_aksi_idx ON audit_log (desa_id, aksi, created_at DESC);

INSERT INTO modul (slug, nama, url, ikon, urut)
SELECT 'audit', 'Jejak Audit', '/audit', 'fa-clipboard-list', coalesce(max(urut), 0) + 1 FROM modul;

INSERT INTO grup_akses (grup_id, modul_id, level)
SELECT ga.grup_id, a.id, 1
FROM grup_akses ga
JOIN modul p ON p.id = ga.modul_id AND p.slug = 'pengguna' AND ga.level >= 3
CROSS JOIN modul a WHERE a.slug = 'audit'
ON CONFLICT DO NOTHING;

INSERT INTO grup_akses (grup_id, modul_id, level)
SELECT g.id, m.id, 3 FROM grup g CROSS JOIN modul m
WHERE g.nama = 'Super Admin' AND m.slug = 'audit'
ON CONFLICT DO NOTHING;
