-- 0013: template surat bawaan tambahan — pengantar nikah, pengantar SKCK, belum menikah, usaha, penghasilan, kelahiran, kematian.
-- Semua bawaan sistem (desa_id NULL, hanya-baca); desa menyalinnya untuk menyesuaikan.

DO $$
DECLARE
    ttd text := $tpl$
<table style="width:100%;margin-top:30px"><tr><td style="width:55%"></td>
<td style="text-align:center">{{nama_desa}}, {{tanggal_surat}}<br>{{jabatan_penandatangan}}<br><br><br><br><b><u>{{nama_penandatangan}}</u></b><br>{{nip_penandatangan}}</td></tr></table>$tpl$;
    pembuka text := $tpl$
<p style="text-align:justify">Yang bertanda tangan di bawah ini {{jabatan_penandatangan}} {{nama_desa}}, Kecamatan {{kecamatan}}, Kabupaten {{kabupaten}}, menerangkan bahwa:</p>$tpl$;
    identitas text := $tpl$
<table style="margin-left:20px">
<tr><td>Nama</td><td>: {{nama}}</td></tr>
<tr><td>NIK</td><td>: {{nik}}</td></tr>
<tr><td>Tempat/Tanggal Lahir</td><td>: {{tempat_tanggal_lahir}}</td></tr>
<tr><td>Jenis Kelamin</td><td>: {{jenis_kelamin}}</td></tr>
<tr><td>Agama</td><td>: {{agama}}</td></tr>
<tr><td>Status Perkawinan</td><td>: {{status_kawin}}</td></tr>
<tr><td>Pekerjaan</td><td>: {{pekerjaan}}</td></tr>
<tr><td>Alamat</td><td>: {{alamat}}, {{wilayah}}</td></tr>
</table>$tpl$;
    penutup text := $tpl$
<p style="text-align:justify">Demikian surat keterangan ini dibuat dengan sebenarnya untuk dipergunakan sebagaimana mestinya.</p>$tpl$;
BEGIN
INSERT INTO surat_template (desa_id, kode, nama, bahasa, html, isian, format_nomor) VALUES

-- ---------------------------------------------------------------- pengantar nikah (model N1)
(NULL, 'SPN', 'Surat Pengantar Nikah (N1)', 'id',
$tpl${{kop_surat}}
<div style="text-align:center"><b><u>SURAT PENGANTAR NIKAH</u></b><br>Nomor: {{nomor_surat}}</div>
<p>Lampiran: Model N1</p>
<p style="text-align:justify">Yang bertanda tangan di bawah ini {{jabatan_penandatangan}} {{nama_desa}}, Kecamatan {{kecamatan}}, Kabupaten {{kabupaten}}, menerangkan dengan sesungguhnya bahwa:</p>
<table style="margin-left:20px">
<tr><td>1. Nama</td><td>: {{nama}}</td></tr>
<tr><td>2. Jenis Kelamin</td><td>: {{jenis_kelamin}}</td></tr>
<tr><td>3. Tempat/Tanggal Lahir</td><td>: {{tempat_tanggal_lahir}}</td></tr>
<tr><td>4. Kewarganegaraan</td><td>: {{warga_negara}}</td></tr>
<tr><td>5. Agama</td><td>: {{agama}}</td></tr>
<tr><td>6. Pekerjaan</td><td>: {{pekerjaan}}</td></tr>
<tr><td>7. Alamat</td><td>: {{alamat}}, {{wilayah}}</td></tr>
<tr><td>8. NIK</td><td>: {{nik}}</td></tr>
<tr><td>9. Status Perkawinan</td><td>: {{status_kawin}}{{keterangan_status}}</td></tr>
<tr><td>10. Nama Ayah</td><td>: {{nama_ayah}}</td></tr>
<tr><td>11. Nama Ibu</td><td>: {{nama_ibu}}</td></tr>
</table>
<p style="text-align:justify">Orang tersebut di atas benar-benar penduduk Desa {{nama_desa}} dan sepanjang pengetahuan kami tidak ada halangan untuk melangsungkan pernikahan dengan:</p>
<table style="margin-left:20px">
<tr><td>Nama calon pasangan</td><td>: {{nama_calon_pasangan}}</td></tr>
<tr><td>Alamat calon pasangan</td><td>: {{alamat_calon_pasangan}}</td></tr>
</table>
<p style="text-align:justify">Rencana pernikahan akan dilangsungkan pada {{tanggal_nikah}} di {{tempat_nikah}}.</p>
<p style="text-align:justify">Demikian surat pengantar ini dibuat untuk diajukan kepada Kantor Urusan Agama (KUA) Kecamatan {{kecamatan}} sebagai kelengkapan persyaratan pendaftaran nikah.</p>$tpl$ || ttd,
'[{"kode":"nama_calon_pasangan","label":"Nama calon pasangan","tipe":"text","wajib":true},{"kode":"alamat_calon_pasangan","label":"Alamat calon pasangan","tipe":"textarea","wajib":false},{"kode":"tanggal_nikah","label":"Rencana tanggal nikah","tipe":"date","wajib":true},{"kode":"tempat_nikah","label":"Tempat akad nikah","tipe":"text","wajib":true},{"kode":"keterangan_status","label":"Keterangan status (mis. cerai hidup/mati, nama pasangan terdahulu)","tipe":"text","wajib":false}]',
'{urut:3}/{kode}/{desa}/{bulan_romawi}/{tahun}'),

-- ---------------------------------------------------------------- pengantar SKCK
(NULL, 'SPSKCK', 'Surat Pengantar SKCK', 'id',
$tpl${{kop_surat}}
<div style="text-align:center"><b><u>SURAT PENGANTAR PEMBUATAN SKCK</u></b><br>Nomor: {{nomor_surat}}</div>
<p>Kepada Yth.<br>Kepala Kepolisian Sektor {{kecamatan}}<br>di tempat</p>$tpl$ || pembuka || identitas || $tpl$
<p style="text-align:justify">Orang tersebut di atas adalah benar penduduk Desa {{nama_desa}} dan sepanjang pengetahuan kami berkelakuan baik serta tidak pernah tersangkut perkara pidana. Surat pengantar ini dibuat untuk keperluan pengurusan Surat Keterangan Catatan Kepolisian (SKCK) dengan tujuan: <b>{{keperluan}}</b>.</p>$tpl$ || penutup || ttd,
'[{"kode":"keperluan","label":"Keperluan SKCK (mis. melamar kerja, CPNS, melanjutkan studi)","tipe":"text","wajib":true}]',
'{urut:3}/{kode}/{desa}/{bulan_romawi}/{tahun}'),

-- ---------------------------------------------------------------- belum menikah
(NULL, 'SKBM', 'Surat Keterangan Belum Menikah', 'id',
$tpl${{kop_surat}}
<div style="text-align:center"><b><u>SURAT KETERANGAN BELUM MENIKAH</u></b><br>Nomor: {{nomor_surat}}</div>$tpl$ || pembuka || identitas || $tpl$
<p style="text-align:justify">Berdasarkan data kependudukan dan sepanjang pengetahuan kami, yang bersangkutan hingga saat ini <b>belum pernah menikah</b>. Surat keterangan ini diberikan untuk keperluan: <b>{{keperluan}}</b>.</p>$tpl$ || penutup || ttd,
'[{"kode":"keperluan","label":"Keperluan","tipe":"text","wajib":true}]',
'{urut:3}/{kode}/{desa}/{bulan_romawi}/{tahun}'),

-- ---------------------------------------------------------------- usaha
(NULL, 'SKU', 'Surat Keterangan Usaha', 'id',
$tpl${{kop_surat}}
<div style="text-align:center"><b><u>SURAT KETERANGAN USAHA</u></b><br>Nomor: {{nomor_surat}}</div>$tpl$ || pembuka || identitas || $tpl$
<p style="text-align:justify">Yang bersangkutan memiliki usaha sebagai berikut:</p>
<table style="margin-left:20px">
<tr><td>Nama usaha</td><td>: {{nama_usaha}}</td></tr>
<tr><td>Jenis usaha</td><td>: {{jenis_usaha}}</td></tr>
<tr><td>Alamat usaha</td><td>: {{alamat_usaha}}</td></tr>
<tr><td>Lama usaha</td><td>: {{lama_usaha}}</td></tr>
</table>
<p style="text-align:justify">Usaha tersebut benar-benar ada dan berjalan di wilayah Desa {{nama_desa}}. Surat keterangan ini diberikan untuk keperluan: <b>{{keperluan}}</b>.</p>$tpl$ || penutup || ttd,
'[{"kode":"nama_usaha","label":"Nama usaha","tipe":"text","wajib":true},{"kode":"jenis_usaha","label":"Jenis usaha","tipe":"text","wajib":true},{"kode":"alamat_usaha","label":"Alamat usaha","tipe":"text","wajib":true},{"kode":"lama_usaha","label":"Lama usaha (mis. 3 tahun)","tipe":"text","wajib":false},{"kode":"keperluan","label":"Keperluan","tipe":"text","wajib":true}]',
'{urut:3}/{kode}/{desa}/{bulan_romawi}/{tahun}'),

-- ---------------------------------------------------------------- penghasilan
(NULL, 'SKPH', 'Surat Keterangan Penghasilan', 'id',
$tpl${{kop_surat}}
<div style="text-align:center"><b><u>SURAT KETERANGAN PENGHASILAN</u></b><br>Nomor: {{nomor_surat}}</div>$tpl$ || pembuka || identitas || $tpl$
<p style="text-align:justify">Berdasarkan pengetahuan kami, yang bersangkutan berpenghasilan rata-rata <b>Rp {{penghasilan}}</b> per bulan. Surat keterangan ini diberikan untuk keperluan: <b>{{keperluan}}</b>.</p>$tpl$ || penutup || ttd,
'[{"kode":"penghasilan","label":"Penghasilan per bulan (Rp)","tipe":"text","wajib":true},{"kode":"keperluan","label":"Keperluan","tipe":"text","wajib":true}]',
'{urut:3}/{kode}/{desa}/{bulan_romawi}/{tahun}'),

-- ---------------------------------------------------------------- kelahiran
(NULL, 'SKL', 'Surat Keterangan Kelahiran', 'id',
$tpl${{kop_surat}}
<div style="text-align:center"><b><u>SURAT KETERANGAN KELAHIRAN</u></b><br>Nomor: {{nomor_surat}}</div>
<p style="text-align:justify">Yang bertanda tangan di bawah ini {{jabatan_penandatangan}} {{nama_desa}}, Kecamatan {{kecamatan}}, Kabupaten {{kabupaten}}, menerangkan bahwa pada:</p>
<table style="margin-left:20px">
<tr><td>Hari/Tanggal</td><td>: {{tanggal_lahir_anak}}</td></tr>
<tr><td>Pukul</td><td>: {{jam_lahir}}</td></tr>
<tr><td>Tempat</td><td>: {{tempat_lahir_anak}}</td></tr>
</table>
<p style="text-align:justify">telah lahir seorang anak <b>{{jenis_kelamin_anak}}</b> bernama <b>{{nama_anak}}</b>, anak dari:</p>
<table style="margin-left:20px">
<tr><td>Nama</td><td>: {{nama}}</td></tr>
<tr><td>NIK</td><td>: {{nik}}</td></tr>
<tr><td>No. Kartu Keluarga</td><td>: {{no_kk}}</td></tr>
<tr><td>Alamat</td><td>: {{alamat}}, {{wilayah}}</td></tr>
</table>
<p style="text-align:justify">Surat keterangan ini dibuat sebagai kelengkapan pengurusan akta kelahiran dan dokumen kependudukan.</p>$tpl$ || ttd,
'[{"kode":"nama_anak","label":"Nama anak","tipe":"text","wajib":true},{"kode":"jenis_kelamin_anak","label":"Jenis kelamin anak","tipe":"text","wajib":true},{"kode":"tanggal_lahir_anak","label":"Tanggal lahir anak","tipe":"date","wajib":true},{"kode":"jam_lahir","label":"Pukul lahir","tipe":"text","wajib":false},{"kode":"tempat_lahir_anak","label":"Tempat lahir","tipe":"text","wajib":true}]',
'{urut:3}/{kode}/{desa}/{bulan_romawi}/{tahun}'),

-- ---------------------------------------------------------------- kematian (pemohon = pelapor; almarhum lewat isian)
(NULL, 'SKM', 'Surat Keterangan Kematian', 'id',
$tpl${{kop_surat}}
<div style="text-align:center"><b><u>SURAT KETERANGAN KEMATIAN</u></b><br>Nomor: {{nomor_surat}}</div>
<p style="text-align:justify">Yang bertanda tangan di bawah ini {{jabatan_penandatangan}} {{nama_desa}}, Kecamatan {{kecamatan}}, Kabupaten {{kabupaten}}, menerangkan bahwa:</p>
<table style="margin-left:20px">
<tr><td>Nama</td><td>: {{nama_almarhum}}</td></tr>
<tr><td>NIK</td><td>: {{nik_almarhum}}</td></tr>
<tr><td>Umur</td><td>: {{umur_almarhum}}</td></tr>
<tr><td>Alamat terakhir</td><td>: {{alamat_almarhum}}</td></tr>
</table>
<p style="text-align:justify">telah meninggal dunia pada hari/tanggal <b>{{tanggal_meninggal}}</b> di {{tempat_meninggal}}, karena {{sebab_meninggal}}.</p>
<p style="text-align:justify">Surat keterangan ini dibuat berdasarkan laporan dari:</p>
<table style="margin-left:20px">
<tr><td>Nama pelapor</td><td>: {{nama}}</td></tr>
<tr><td>NIK</td><td>: {{nik}}</td></tr>
<tr><td>Hubungan dengan yang meninggal</td><td>: {{hubungan_pelapor}}</td></tr>
<tr><td>Alamat</td><td>: {{alamat}}, {{wilayah}}</td></tr>
</table>
<p style="text-align:justify">Demikian surat keterangan ini dibuat dengan sebenarnya untuk dipergunakan sebagaimana mestinya.</p>$tpl$ || ttd,
'[{"kode":"nama_almarhum","label":"Nama yang meninggal","tipe":"text","wajib":true},{"kode":"nik_almarhum","label":"NIK yang meninggal","tipe":"text","wajib":false},{"kode":"umur_almarhum","label":"Umur","tipe":"text","wajib":false},{"kode":"alamat_almarhum","label":"Alamat terakhir","tipe":"text","wajib":true},{"kode":"tanggal_meninggal","label":"Tanggal meninggal","tipe":"date","wajib":true},{"kode":"tempat_meninggal","label":"Tempat meninggal","tipe":"text","wajib":true},{"kode":"sebab_meninggal","label":"Sebab meninggal","tipe":"text","wajib":true},{"kode":"hubungan_pelapor","label":"Hubungan pelapor dengan yang meninggal","tipe":"text","wajib":true}]',
'{urut:3}/{kode}/{desa}/{bulan_romawi}/{tahun}');
END $$;
