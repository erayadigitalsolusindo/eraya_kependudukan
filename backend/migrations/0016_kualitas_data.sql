-- 0016: modul "Data Perlu Diperbaiki" (deteksi data janggal/tidak lengkap, hanya baca).
-- Hak awal mengikuti modul Penduduk pada tiap grup (Super Admin: penuh).

INSERT INTO modul (slug, nama, url, ikon, urut)
SELECT 'kualitas', 'Data Perlu Diperbaiki', '/kualitas', 'fa-exclamation-triangle', coalesce(max(urut), 0) + 1 FROM modul;

INSERT INTO grup_akses (grup_id, modul_id, level)
SELECT ga.grup_id, k.id, ga.level
FROM grup_akses ga
JOIN modul p ON p.id = ga.modul_id AND p.slug = 'penduduk' AND ga.level >= 1
CROSS JOIN modul k WHERE k.slug = 'kualitas'
ON CONFLICT DO NOTHING;

INSERT INTO grup_akses (grup_id, modul_id, level)
SELECT g.id, m.id, 3 FROM grup g CROSS JOIN modul m
WHERE g.nama = 'Super Admin' AND m.slug = 'kualitas'
ON CONFLICT DO NOTHING;
