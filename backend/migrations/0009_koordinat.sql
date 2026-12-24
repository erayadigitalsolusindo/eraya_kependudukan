-- 0009: koordinat tempat tinggal penduduk (peta OpenStreetMap di aplikasi).
ALTER TABLE penduduk_detail
    ADD COLUMN latitude  double precision CHECK (latitude  IS NULL OR latitude  BETWEEN -90 AND 90),
    ADD COLUMN longitude double precision CHECK (longitude IS NULL OR longitude BETWEEN -180 AND 180);
