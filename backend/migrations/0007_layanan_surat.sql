-- 0007: layanan surat — template, perangkat (penandatangan), nomor surat (counter atomik), arsip (dipartisi per tahun).
-- Semua tabel per desa (desa_id + RLS). Template bawaan (desa_id NULL) terlihat semua desa tetapi hanya-baca.

CREATE FUNCTION ensure_int_year_partitions(parent regclass, from_year int, to_year int) RETURNS void
LANGUAGE plpgsql SECURITY DEFINER SET search_path = public, pg_temp AS $$
DECLARE
    base text := (SELECT relname FROM pg_class WHERE oid = parent);
    y int;
    part regclass;
BEGIN
    IF base NOT IN ('surat_arsip') THEN
        RAISE EXCEPTION 'tabel % tidak dikelola ensure_int_year_partitions', base;
    END IF;
    FOR y IN from_year..to_year LOOP
        EXECUTE format('CREATE TABLE IF NOT EXISTS %I PARTITION OF %s FOR VALUES FROM (%s) TO (%s)', base || '_' || y, parent, y, y + 1);
    END LOOP;
    FOR part IN SELECT i.inhrelid::regclass FROM pg_inherits i WHERE i.inhparent = parent LOOP
        EXECUTE format('ALTER TABLE %s ENABLE ROW LEVEL SECURITY', part);
    END LOOP;
END $$;
REVOKE ALL ON FUNCTION ensure_int_year_partitions(regclass, int, int) FROM PUBLIC;
COMMENT ON FUNCTION ensure_int_year_partitions IS 'Partisi tahunan untuk tabel yang dipartisi RANGE pada kolom tahun (smallint).';

-- ---------------------------------------------------------------- perangkat desa (penandatangan)
CREATE TABLE pamong (
    id bigserial PRIMARY KEY,
    desa_id int NOT NULL DEFAULT current_desa() REFERENCES desa(id),
    nama text NOT NULL,
    jabatan text NOT NULL,
    nip text,
    aktif boolean NOT NULL DEFAULT true,
    urut int NOT NULL DEFAULT 0,
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (desa_id, id)
);
CREATE INDEX pamong_desa_idx ON pamong (desa_id, aktif, urut);

-- ---------------------------------------------------------------- template surat
CREATE TABLE surat_template (
    id bigserial PRIMARY KEY,
    desa_id int DEFAULT current_desa() REFERENCES desa(id),           -- NULL = bawaan sistem
    kode text NOT NULL CHECK (kode ~ '^[A-Za-z0-9._-]{1,20}$'),
    nama text NOT NULL,
    bahasa text NOT NULL DEFAULT 'id' CHECK (bahasa IN ('id', 'en')),
    html text NOT NULL,
    isian jsonb NOT NULL DEFAULT '[]',                                -- isian tambahan: [{kode,label,tipe,wajib}]
    orientasi text NOT NULL DEFAULT 'portrait' CHECK (orientasi IN ('portrait', 'landscape')),
    ukuran text NOT NULL DEFAULT 'A4' CHECK (ukuran IN ('A4', 'F4', 'Legal', 'Letter')),
    margin_atas smallint NOT NULL DEFAULT 20 CHECK (margin_atas BETWEEN 0 AND 60),
    margin_kanan smallint NOT NULL DEFAULT 20 CHECK (margin_kanan BETWEEN 0 AND 60),
    margin_bawah smallint NOT NULL DEFAULT 20 CHECK (margin_bawah BETWEEN 0 AND 60),
    margin_kiri smallint NOT NULL DEFAULT 20 CHECK (margin_kiri BETWEEN 0 AND 60),
    format_nomor text NOT NULL DEFAULT '{urut:3}/{kode}/{desa}/{bulan_romawi}/{tahun}',
    nomor_per_jenis boolean NOT NULL DEFAULT false,                   -- true = urutan nomor terpisah per template
    aktif boolean NOT NULL DEFAULT true,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE NULLS NOT DISTINCT (desa_id, kode)
);
CREATE INDEX surat_template_desa_idx ON surat_template (desa_id, aktif);

-- ---------------------------------------------------------------- counter nomor surat (per desa, tahun, lingkup)
CREATE TABLE surat_counter (
    desa_id int NOT NULL DEFAULT current_desa() REFERENCES desa(id),
    tahun smallint NOT NULL,
    scope text NOT NULL DEFAULT '',          -- '' = satu urutan untuk semua jenis; selain itu id template
    terakhir int NOT NULL DEFAULT 0,
    PRIMARY KEY (desa_id, tahun, scope)
);

-- ---------------------------------------------------------------- arsip surat (dipartisi per tahun)
CREATE SEQUENCE surat_arsip_id_seq;
CREATE TABLE surat_arsip (
    id bigint NOT NULL DEFAULT nextval('surat_arsip_id_seq'),
    desa_id int NOT NULL DEFAULT current_desa() REFERENCES desa(id),
    tahun smallint NOT NULL,
    tanggal date NOT NULL,
    status text NOT NULL DEFAULT 'konsep' CHECK (status IN ('konsep', 'terbit', 'batal')),
    template_id bigint,                      -- referensi lunak (template bisa berubah/dihapus); snapshot di bawah
    template_kode text NOT NULL,
    template_nama text NOT NULL,
    tata_letak jsonb NOT NULL DEFAULT '{}',  -- snapshot bahasa/ukuran/orientasi/margin saat dibuat
    penduduk_id bigint NOT NULL,
    pemohon_nama text NOT NULL,
    pemohon_nik text NOT NULL,
    pamong_id bigint,
    penandatangan_nama text,
    penandatangan_jabatan text,
    penandatangan_nip text,
    isian jsonb NOT NULL DEFAULT '{}',
    nomor_scope text,
    nomor_urut int,
    nomor_surat text,
    isi_html text,                           -- snapshot isi final saat diterbitkan (tidak berubah walau template/penduduk berubah)
    alasan_batal text,
    dibuat_oleh bigint REFERENCES users(id),
    diterbitkan_oleh bigint REFERENCES users(id),
    diterbitkan_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (id, tahun),
    CHECK (tahun = extract(year FROM tanggal)),
    CHECK (status = 'konsep' OR (nomor_surat IS NOT NULL AND isi_html IS NOT NULL)),
    FOREIGN KEY (desa_id, penduduk_id) REFERENCES penduduk (desa_id, id)
) PARTITION BY RANGE (tahun);
ALTER SEQUENCE surat_arsip_id_seq OWNED BY surat_arsip.id;
-- nomor urut unik per desa/tahun/lingkup (kunci partisi `tahun` ada di indeks)
CREATE UNIQUE INDEX surat_arsip_nomor_uq ON surat_arsip (desa_id, tahun, nomor_scope, nomor_urut) WHERE nomor_urut IS NOT NULL;
CREATE INDEX surat_arsip_list_idx ON surat_arsip (desa_id, tahun, id DESC);
CREATE INDEX surat_arsip_status_idx ON surat_arsip (desa_id, status, tahun);
CREATE INDEX surat_arsip_penduduk_idx ON surat_arsip (desa_id, penduduk_id);
CREATE INDEX surat_arsip_nama_trgm_idx ON surat_arsip USING gin (desa_id, pemohon_nama gin_trgm_ops);
CREATE TABLE surat_arsip_pre2020 PARTITION OF surat_arsip FOR VALUES FROM (MINVALUE) TO (2020);
CREATE TABLE surat_arsip_default PARTITION OF surat_arsip DEFAULT;
SELECT ensure_int_year_partitions('surat_arsip', 2020, extract(year FROM current_date)::int + 2);

-- ---------------------------------------------------------------- RLS
DO $$
DECLARE t text;
BEGIN
    FOREACH t IN ARRAY ARRAY['pamong', 'surat_counter', 'surat_arsip'] LOOP
        EXECUTE format('ALTER TABLE %I ENABLE ROW LEVEL SECURITY', t);
        EXECUTE format('ALTER TABLE %I FORCE ROW LEVEL SECURITY', t);
        EXECUTE format('CREATE POLICY tenant_isolation ON %I USING (desa_id = current_desa()) WITH CHECK (desa_id = current_desa())', t);
    END LOOP;
END $$;
-- template: semua desa boleh MELIHAT bawaan (desa_id NULL); mengubah hanya milik desa sendiri
ALTER TABLE surat_template ENABLE ROW LEVEL SECURITY;
ALTER TABLE surat_template FORCE ROW LEVEL SECURITY;
CREATE POLICY tpl_select ON surat_template FOR SELECT USING (desa_id IS NULL OR desa_id = current_desa());
CREATE POLICY tpl_insert ON surat_template FOR INSERT WITH CHECK (desa_id = current_desa());
CREATE POLICY tpl_update ON surat_template FOR UPDATE USING (desa_id = current_desa()) WITH CHECK (desa_id = current_desa());
CREATE POLICY tpl_delete ON surat_template FOR DELETE USING (desa_id = current_desa());

-- ---------------------------------------------------------------- template bawaan
INSERT INTO surat_template (desa_id, kode, nama, bahasa, html, isian) VALUES
(NULL, 'SKD', 'Surat Keterangan Domisili', 'id', $tpl${{kop_surat}}
<div style="text-align:center"><b><u>SURAT KETERANGAN DOMISILI</u></b><br>Nomor: {{nomor_surat}}</div>
<p style="text-align:justify">Yang bertanda tangan di bawah ini {{jabatan_penandatangan}} {{nama_desa}}, Kecamatan {{kecamatan}}, Kabupaten {{kabupaten}}, menerangkan bahwa:</p>
<table style="margin-left:20px">
<tr><td>Nama</td><td>: {{nama}}</td></tr>
<tr><td>NIK</td><td>: {{nik}}</td></tr>
<tr><td>Tempat/Tanggal Lahir</td><td>: {{tempat_tanggal_lahir}}</td></tr>
<tr><td>Jenis Kelamin</td><td>: {{jenis_kelamin}}</td></tr>
<tr><td>Agama</td><td>: {{agama}}</td></tr>
<tr><td>Status Perkawinan</td><td>: {{status_kawin}}</td></tr>
<tr><td>Pekerjaan</td><td>: {{pekerjaan}}</td></tr>
<tr><td>Alamat</td><td>: {{alamat}}, {{wilayah}}</td></tr>
</table>
<p style="text-align:justify">Nama tersebut di atas benar-benar berdomisili di wilayah Desa {{nama_desa}}. Surat keterangan ini dibuat untuk keperluan: <b>{{keperluan}}</b>.</p>
<p style="text-align:justify">Demikian surat keterangan ini dibuat dengan sebenarnya untuk dipergunakan sebagaimana mestinya.</p>
<table style="width:100%;margin-top:30px"><tr><td style="width:55%"></td>
<td style="text-align:center">{{nama_desa}}, {{tanggal_surat}}<br>{{jabatan_penandatangan}}<br><br><br><br><b><u>{{nama_penandatangan}}</u></b><br>{{nip_penandatangan}}</td></tr></table>$tpl$,
'[{"kode":"keperluan","label":"Keperluan","tipe":"text","wajib":true}]'),
(NULL, 'SKTM', 'Surat Keterangan Tidak Mampu', 'id', $tpl${{kop_surat}}
<div style="text-align:center"><b><u>SURAT KETERANGAN TIDAK MAMPU</u></b><br>Nomor: {{nomor_surat}}</div>
<p style="text-align:justify">Yang bertanda tangan di bawah ini {{jabatan_penandatangan}} {{nama_desa}}, Kecamatan {{kecamatan}}, Kabupaten {{kabupaten}}, menerangkan bahwa:</p>
<table style="margin-left:20px">
<tr><td>Nama</td><td>: {{nama}}</td></tr>
<tr><td>NIK</td><td>: {{nik}}</td></tr>
<tr><td>No. Kartu Keluarga</td><td>: {{no_kk}}</td></tr>
<tr><td>Tempat/Tanggal Lahir</td><td>: {{tempat_tanggal_lahir}}</td></tr>
<tr><td>Pekerjaan</td><td>: {{pekerjaan}}</td></tr>
<tr><td>Alamat</td><td>: {{alamat}}, {{wilayah}}</td></tr>
</table>
<p style="text-align:justify">Berdasarkan pengetahuan kami, yang bersangkutan termasuk keluarga yang kurang mampu secara ekonomi. Surat keterangan ini diberikan untuk keperluan: <b>{{keperluan}}</b>.</p>
<p style="text-align:justify">Demikian surat keterangan ini dibuat dengan sebenarnya untuk dipergunakan sebagaimana mestinya.</p>
<table style="width:100%;margin-top:30px"><tr><td style="width:55%"></td>
<td style="text-align:center">{{nama_desa}}, {{tanggal_surat}}<br>{{jabatan_penandatangan}}<br><br><br><br><b><u>{{nama_penandatangan}}</u></b><br>{{nip_penandatangan}}</td></tr></table>$tpl$,
'[{"kode":"keperluan","label":"Keperluan","tipe":"text","wajib":true}]'),
(NULL, 'SP', 'Surat Pengantar', 'id', $tpl${{kop_surat}}
<div style="text-align:center"><b><u>SURAT PENGANTAR</u></b><br>Nomor: {{nomor_surat}}</div>
<p>Kepada Yth.<br>{{tujuan}}<br>di tempat</p>
<p style="text-align:justify">Yang bertanda tangan di bawah ini {{jabatan_penandatangan}} {{nama_desa}}, Kecamatan {{kecamatan}}, Kabupaten {{kabupaten}}, dengan ini mengantarkan:</p>
<table style="margin-left:20px">
<tr><td>Nama</td><td>: {{nama}}</td></tr>
<tr><td>NIK</td><td>: {{nik}}</td></tr>
<tr><td>Alamat</td><td>: {{alamat}}, {{wilayah}}</td></tr>
</table>
<p style="text-align:justify">Keperluan: {{keperluan}}</p>
<p style="text-align:justify">Demikian surat pengantar ini dibuat agar dapat dipergunakan sebagaimana mestinya.</p>
<table style="width:100%;margin-top:30px"><tr><td style="width:55%"></td>
<td style="text-align:center">{{nama_desa}}, {{tanggal_surat}}<br>{{jabatan_penandatangan}}<br><br><br><br><b><u>{{nama_penandatangan}}</u></b><br>{{nip_penandatangan}}</td></tr></table>$tpl$,
'[{"kode":"tujuan","label":"Ditujukan kepada","tipe":"text","wajib":true},{"kode":"keperluan","label":"Keperluan","tipe":"textarea","wajib":true}]'),
(NULL, 'COR', 'Certificate of Residence', 'en', $tpl${{kop_surat}}
<div style="text-align:center"><b><u>CERTIFICATE OF RESIDENCE</u></b><br>No: {{nomor_surat}}</div>
<p style="text-align:justify">The undersigned, {{jabatan_penandatangan}} of {{nama_desa}} Village, {{kecamatan}} District, {{kabupaten}} Regency, hereby certifies that:</p>
<table style="margin-left:20px">
<tr><td>Name</td><td>: {{nama}}</td></tr>
<tr><td>National ID (NIK)</td><td>: {{nik}}</td></tr>
<tr><td>Place/Date of Birth</td><td>: {{tempat_tanggal_lahir}}</td></tr>
<tr><td>Sex</td><td>: {{jenis_kelamin}}</td></tr>
<tr><td>Nationality</td><td>: {{warga_negara}}</td></tr>
<tr><td>Address</td><td>: {{alamat}}, {{wilayah}}</td></tr>
</table>
<p style="text-align:justify">is a resident of {{nama_desa}} Village. This certificate is issued for: <b>{{keperluan}}</b>.</p>
<table style="width:100%;margin-top:30px"><tr><td style="width:55%"></td>
<td style="text-align:center">{{nama_desa}}, {{tanggal_surat}}<br>{{jabatan_penandatangan}}<br><br><br><br><b><u>{{nama_penandatangan}}</u></b><br>{{nip_penandatangan}}</td></tr></table>$tpl$,
'[{"kode":"keperluan","label":"Purpose","tipe":"text","wajib":true}]');

COMMENT ON TABLE surat_template IS 'Template surat: HTML dengan placeholder {{kode}}. desa_id NULL = bawaan sistem (hanya-baca; salin untuk mengubah).';
COMMENT ON TABLE surat_counter IS 'Nomor urut terakhir per desa/tahun/lingkup; dinaikkan atomik saat surat diterbitkan.';
COMMENT ON TABLE surat_arsip IS 'Arsip surat per desa, dipartisi per tahun. Isi final disimpan sebagai snapshot saat diterbitkan.';
