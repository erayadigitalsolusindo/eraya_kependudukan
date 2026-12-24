-- 0012: kata sandi penduduk untuk layanan mandiri (hanya hash bcrypt; tidak pernah dikembalikan oleh API).
ALTER TABLE penduduk_detail
    ADD COLUMN password_hash text,
    ADD COLUMN password_updated_at timestamptz;
