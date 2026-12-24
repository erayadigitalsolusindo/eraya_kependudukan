-- 0023: melengkapi rangkaian formulir nikah (model N): N2 asal-usul, N3 persetujuan mempelai, N4 keterangan orang tua,
-- N5 izin orang tua, N6 kematian suami/istri. (N1 = SPN sudah ada di 0013.) Bawaan sistem (desa_id NULL, hanya-baca).
-- Pemohon (penduduk terpilih) = calon pengantin, kecuali N5 (orang tua pemberi izin) dan N6 (suami/istri yang ditinggalkan).

DO $$
DECLARE
    ttd text := $tpl$
<table style="width:100%;margin-top:30px"><tr><td style="width:55%"></td>
<td style="text-align:center">{{nama_desa}}, {{tanggal_surat}}<br>{{jabatan_penandatangan}}<br><br><br><br><b><u>{{nama_penandatangan}}</u></b><br>{{nip_penandatangan}}</td></tr></table>$tpl$;
    pembuka text := $tpl$
<p style="text-align:justify">Yang bertanda tangan di bawah ini {{jabatan_penandatangan}} {{nama_desa}}, Kecamatan {{kecamatan}}, Kabupaten {{kabupaten}}, menerangkan dengan sesungguhnya bahwa:</p>$tpl$;
    fmt_nomor text := '{urut:3}/{kode}/{desa}/{bulan_romawi}/{tahun}';
BEGIN
INSERT INTO surat_template (desa_id, kode, nama, bahasa, html, isian, format_nomor) VALUES

-- ---------------------------------------------------------------- N2: asal-usul calon pengantin
(NULL, 'SN2', 'Surat Keterangan Asal-Usul (N2)', 'id',
$tpl${{kop_surat}}
<div style="text-align:center"><b><u>SURAT KETERANGAN ASAL-USUL</u></b><br>Nomor: {{nomor_surat}}<br><i>Lampiran Model N2</i></div>$tpl$ || pembuka || $tpl$
<p><b>I. Calon pengantin</b></p>
<table style="margin-left:20px">
<tr><td>1. Nama lengkap dan alias</td><td>: {{nama}}</td></tr>
<tr><td>2. Jenis kelamin</td><td>: {{jenis_kelamin}}</td></tr>
<tr><td>3. Tempat/Tanggal Lahir</td><td>: {{tempat_tanggal_lahir}}</td></tr>
<tr><td>4. Kewarganegaraan</td><td>: {{warga_negara}}</td></tr>
<tr><td>5. Agama</td><td>: {{agama}}</td></tr>
<tr><td>6. Pekerjaan</td><td>: {{pekerjaan}}</td></tr>
<tr><td>7. NIK</td><td>: {{nik}}</td></tr>
<tr><td>8. Alamat</td><td>: {{alamat}}, {{wilayah}}</td></tr>
</table>
<p><b>II. Ayah kandung</b></p>
<table style="margin-left:20px">
<tr><td>Nama lengkap dan alias</td><td>: {{nama_ayah}}</td></tr>
<tr><td>NIK</td><td>: {{nik_ayah}}</td></tr>
<tr><td>Tempat/Tanggal Lahir</td><td>: {{ttl_ayah}}</td></tr>
<tr><td>Kewarganegaraan</td><td>: {{warga_negara_ayah}}</td></tr>
<tr><td>Agama</td><td>: {{agama_ayah}}</td></tr>
<tr><td>Pekerjaan</td><td>: {{pekerjaan_ayah}}</td></tr>
<tr><td>Alamat</td><td>: {{alamat_ayah}}</td></tr>
</table>
<p><b>III. Ibu kandung</b></p>
<table style="margin-left:20px">
<tr><td>Nama lengkap dan alias</td><td>: {{nama_ibu}}</td></tr>
<tr><td>NIK</td><td>: {{nik_ibu}}</td></tr>
<tr><td>Tempat/Tanggal Lahir</td><td>: {{ttl_ibu}}</td></tr>
<tr><td>Kewarganegaraan</td><td>: {{warga_negara_ibu}}</td></tr>
<tr><td>Agama</td><td>: {{agama_ibu}}</td></tr>
<tr><td>Pekerjaan</td><td>: {{pekerjaan_ibu}}</td></tr>
<tr><td>Alamat</td><td>: {{alamat_ibu}}</td></tr>
</table>
<p style="text-align:justify">Demikian surat keterangan asal-usul ini dibuat dengan mengingat sumpah jabatan dan untuk dipergunakan sebagaimana mestinya.</p>$tpl$ || ttd,
'[{"kode":"nik_ayah","label":"NIK ayah","tipe":"text","wajib":false},{"kode":"ttl_ayah","label":"Tempat/tanggal lahir ayah","tipe":"text","wajib":false},{"kode":"warga_negara_ayah","label":"Kewarganegaraan ayah","tipe":"text","wajib":false},{"kode":"agama_ayah","label":"Agama ayah","tipe":"text","wajib":false},{"kode":"pekerjaan_ayah","label":"Pekerjaan ayah","tipe":"text","wajib":false},{"kode":"alamat_ayah","label":"Alamat ayah","tipe":"textarea","wajib":false},{"kode":"nik_ibu","label":"NIK ibu","tipe":"text","wajib":false},{"kode":"ttl_ibu","label":"Tempat/tanggal lahir ibu","tipe":"text","wajib":false},{"kode":"warga_negara_ibu","label":"Kewarganegaraan ibu","tipe":"text","wajib":false},{"kode":"agama_ibu","label":"Agama ibu","tipe":"text","wajib":false},{"kode":"pekerjaan_ibu","label":"Pekerjaan ibu","tipe":"text","wajib":false},{"kode":"alamat_ibu","label":"Alamat ibu","tipe":"textarea","wajib":false}]',
fmt_nomor),

-- ---------------------------------------------------------------- N3: persetujuan mempelai
(NULL, 'SN3', 'Surat Persetujuan Mempelai (N3)', 'id',
$tpl${{kop_surat}}
<div style="text-align:center"><b><u>SURAT PERSETUJUAN MEMPELAI</u></b><br>Nomor: {{nomor_surat}}<br><i>Lampiran Model N3</i></div>
<p style="text-align:justify">Yang bertanda tangan di bawah ini:</p>
<p><b>1. Calon suami</b></p>
<table style="margin-left:20px">
<tr><td>Nama lengkap dan alias</td><td>: {{nama_calon_suami}}</td></tr>
<tr><td>Bin</td><td>: {{bin_calon_suami}}</td></tr>
<tr><td>Tempat/Tanggal Lahir</td><td>: {{ttl_calon_suami}}</td></tr>
<tr><td>Kewarganegaraan</td><td>: Indonesia</td></tr>
<tr><td>Agama</td><td>: {{agama_calon_suami}}</td></tr>
<tr><td>Pekerjaan</td><td>: {{pekerjaan_calon_suami}}</td></tr>
<tr><td>Alamat</td><td>: {{alamat_calon_suami}}</td></tr>
</table>
<p><b>2. Calon istri</b></p>
<table style="margin-left:20px">
<tr><td>Nama lengkap dan alias</td><td>: {{nama_calon_istri}}</td></tr>
<tr><td>Binti</td><td>: {{binti_calon_istri}}</td></tr>
<tr><td>Tempat/Tanggal Lahir</td><td>: {{ttl_calon_istri}}</td></tr>
<tr><td>Kewarganegaraan</td><td>: Indonesia</td></tr>
<tr><td>Agama</td><td>: {{agama_calon_istri}}</td></tr>
<tr><td>Pekerjaan</td><td>: {{pekerjaan_calon_istri}}</td></tr>
<tr><td>Alamat</td><td>: {{alamat_calon_istri}}</td></tr>
</table>
<p style="text-align:justify">Dengan ini menyatakan bahwa kami <b>menyetujui</b> untuk melangsungkan pernikahan atas kehendak sendiri, tanpa paksaan dari pihak mana pun, yang dicatat/dilaksanakan pada {{tanggal_nikah}} di {{tempat_nikah}}.</p>
<p style="text-align:justify">Demikian surat persetujuan ini dibuat untuk dipergunakan sebagaimana mestinya.</p>
<table style="width:100%;margin-top:30px"><tr>
<td style="width:50%;text-align:center">Calon suami<br><br><br><br><b><u>{{nama_calon_suami}}</u></b></td>
<td style="text-align:center">Calon istri<br><br><br><br><b><u>{{nama_calon_istri}}</u></b></td></tr></table>
<p style="text-align:center;margin-top:20px">Mengetahui,</p>$tpl$ || ttd,
'[{"kode":"nama_calon_suami","label":"Nama calon suami","tipe":"text","wajib":true},{"kode":"bin_calon_suami","label":"Bin (nama ayah calon suami)","tipe":"text","wajib":false},{"kode":"ttl_calon_suami","label":"Tempat/tanggal lahir calon suami","tipe":"text","wajib":true},{"kode":"agama_calon_suami","label":"Agama calon suami","tipe":"text","wajib":false},{"kode":"pekerjaan_calon_suami","label":"Pekerjaan calon suami","tipe":"text","wajib":false},{"kode":"alamat_calon_suami","label":"Alamat calon suami","tipe":"textarea","wajib":true},{"kode":"nama_calon_istri","label":"Nama calon istri","tipe":"text","wajib":true},{"kode":"binti_calon_istri","label":"Binti (nama ayah calon istri)","tipe":"text","wajib":false},{"kode":"ttl_calon_istri","label":"Tempat/tanggal lahir calon istri","tipe":"text","wajib":true},{"kode":"agama_calon_istri","label":"Agama calon istri","tipe":"text","wajib":false},{"kode":"pekerjaan_calon_istri","label":"Pekerjaan calon istri","tipe":"text","wajib":false},{"kode":"alamat_calon_istri","label":"Alamat calon istri","tipe":"textarea","wajib":true},{"kode":"tanggal_nikah","label":"Rencana tanggal nikah","tipe":"date","wajib":true},{"kode":"tempat_nikah","label":"Tempat akad nikah","tipe":"text","wajib":true}]',
fmt_nomor),

-- ---------------------------------------------------------------- N4: keterangan tentang orang tua
(NULL, 'SN4', 'Surat Keterangan tentang Orang Tua (N4)', 'id',
$tpl${{kop_surat}}
<div style="text-align:center"><b><u>SURAT KETERANGAN TENTANG ORANG TUA</u></b><br>Nomor: {{nomor_surat}}<br><i>Lampiran Model N4</i></div>$tpl$ || pembuka || $tpl$
<p><b>I. Ayah</b></p>
<table style="margin-left:20px">
<tr><td>Nama lengkap dan alias</td><td>: {{nama_ayah}}</td></tr>
<tr><td>Bin</td><td>: {{bin_ayah}}</td></tr>
<tr><td>NIK</td><td>: {{nik_ayah}}</td></tr>
<tr><td>Tempat/Tanggal Lahir</td><td>: {{ttl_ayah}}</td></tr>
<tr><td>Kewarganegaraan</td><td>: {{warga_negara_ayah}}</td></tr>
<tr><td>Agama</td><td>: {{agama_ayah}}</td></tr>
<tr><td>Pekerjaan</td><td>: {{pekerjaan_ayah}}</td></tr>
<tr><td>Alamat</td><td>: {{alamat_ayah}}</td></tr>
</table>
<p><b>II. Ibu</b></p>
<table style="margin-left:20px">
<tr><td>Nama lengkap dan alias</td><td>: {{nama_ibu}}</td></tr>
<tr><td>Binti</td><td>: {{binti_ibu}}</td></tr>
<tr><td>NIK</td><td>: {{nik_ibu}}</td></tr>
<tr><td>Tempat/Tanggal Lahir</td><td>: {{ttl_ibu}}</td></tr>
<tr><td>Kewarganegaraan</td><td>: {{warga_negara_ibu}}</td></tr>
<tr><td>Agama</td><td>: {{agama_ibu}}</td></tr>
<tr><td>Pekerjaan</td><td>: {{pekerjaan_ibu}}</td></tr>
<tr><td>Alamat</td><td>: {{alamat_ibu}}</td></tr>
</table>
<p style="text-align:justify">adalah benar orang tua kandung dari:</p>
<table style="margin-left:20px">
<tr><td>Nama</td><td>: {{nama}}</td></tr>
<tr><td>NIK</td><td>: {{nik}}</td></tr>
<tr><td>Tempat/Tanggal Lahir</td><td>: {{tempat_tanggal_lahir}}</td></tr>
<tr><td>Alamat</td><td>: {{alamat}}, {{wilayah}}</td></tr>
</table>
<p style="text-align:justify">Demikian surat keterangan ini dibuat dengan sebenarnya untuk dipergunakan sebagai kelengkapan persyaratan pernikahan.</p>$tpl$ || ttd,
'[{"kode":"bin_ayah","label":"Bin (nama ayah dari ayah)","tipe":"text","wajib":false},{"kode":"nik_ayah","label":"NIK ayah","tipe":"text","wajib":false},{"kode":"ttl_ayah","label":"Tempat/tanggal lahir ayah","tipe":"text","wajib":false},{"kode":"warga_negara_ayah","label":"Kewarganegaraan ayah","tipe":"text","wajib":false},{"kode":"agama_ayah","label":"Agama ayah","tipe":"text","wajib":false},{"kode":"pekerjaan_ayah","label":"Pekerjaan ayah","tipe":"text","wajib":false},{"kode":"alamat_ayah","label":"Alamat ayah","tipe":"textarea","wajib":false},{"kode":"binti_ibu","label":"Binti (nama ayah dari ibu)","tipe":"text","wajib":false},{"kode":"nik_ibu","label":"NIK ibu","tipe":"text","wajib":false},{"kode":"ttl_ibu","label":"Tempat/tanggal lahir ibu","tipe":"text","wajib":false},{"kode":"warga_negara_ibu","label":"Kewarganegaraan ibu","tipe":"text","wajib":false},{"kode":"agama_ibu","label":"Agama ibu","tipe":"text","wajib":false},{"kode":"pekerjaan_ibu","label":"Pekerjaan ibu","tipe":"text","wajib":false},{"kode":"alamat_ibu","label":"Alamat ibu","tipe":"textarea","wajib":false}]',
fmt_nomor),

-- ---------------------------------------------------------------- N5: izin orang tua (pemohon = orang tua/wali)
(NULL, 'SN5', 'Surat Izin Orang Tua (N5)', 'id',
$tpl${{kop_surat}}
<div style="text-align:center"><b><u>SURAT IZIN ORANG TUA</u></b><br>Nomor: {{nomor_surat}}<br><i>Lampiran Model N5</i></div>
<p style="text-align:justify">Yang bertanda tangan di bawah ini:</p>
<table style="margin-left:20px">
<tr><td>Nama lengkap dan alias</td><td>: {{nama}}</td></tr>
<tr><td>NIK</td><td>: {{nik}}</td></tr>
<tr><td>Tempat/Tanggal Lahir</td><td>: {{tempat_tanggal_lahir}}</td></tr>
<tr><td>Kewarganegaraan</td><td>: {{warga_negara}}</td></tr>
<tr><td>Agama</td><td>: {{agama}}</td></tr>
<tr><td>Pekerjaan</td><td>: {{pekerjaan}}</td></tr>
<tr><td>Alamat</td><td>: {{alamat}}, {{wilayah}}</td></tr>
</table>
<p style="text-align:justify">adalah <b>{{hubungan_wali}}</b> dari calon pengantin:</p>
<table style="margin-left:20px">
<tr><td>Nama lengkap dan alias</td><td>: {{nama_anak}}</td></tr>
<tr><td>Tempat/Tanggal Lahir</td><td>: {{ttl_anak}}</td></tr>
<tr><td>Pekerjaan</td><td>: {{pekerjaan_anak}}</td></tr>
<tr><td>Alamat</td><td>: {{alamat_anak}}</td></tr>
</table>
<p style="text-align:justify">Dengan ini memberikan <b>izin</b> kepada anak tersebut untuk melangsungkan pernikahan dengan:</p>
<table style="margin-left:20px">
<tr><td>Nama calon pasangan</td><td>: {{nama_calon_pasangan}}</td></tr>
<tr><td>Alamat calon pasangan</td><td>: {{alamat_calon_pasangan}}</td></tr>
</table>
<p style="text-align:justify">Demikian surat izin ini dibuat dengan penuh kesadaran dan tanpa paksaan untuk dipergunakan sebagaimana mestinya.</p>
<table style="width:100%;margin-top:30px"><tr>
<td style="width:50%;text-align:center">Yang memberi izin<br><br><br><br><b><u>{{nama}}</u></b></td>
<td style="text-align:center">{{nama_desa}}, {{tanggal_surat}}<br>Mengetahui,<br>{{jabatan_penandatangan}}<br><br><br><br><b><u>{{nama_penandatangan}}</u></b><br>{{nip_penandatangan}}</td></tr></table>$tpl$,
'[{"kode":"hubungan_wali","label":"Hubungan dengan calon pengantin (ayah kandung / ibu kandung / wali)","tipe":"text","wajib":true},{"kode":"nama_anak","label":"Nama calon pengantin","tipe":"text","wajib":true},{"kode":"ttl_anak","label":"Tempat/tanggal lahir calon pengantin","tipe":"text","wajib":true},{"kode":"pekerjaan_anak","label":"Pekerjaan calon pengantin","tipe":"text","wajib":false},{"kode":"alamat_anak","label":"Alamat calon pengantin","tipe":"textarea","wajib":true},{"kode":"nama_calon_pasangan","label":"Nama calon pasangan","tipe":"text","wajib":true},{"kode":"alamat_calon_pasangan","label":"Alamat calon pasangan","tipe":"textarea","wajib":false}]',
fmt_nomor),

-- ---------------------------------------------------------------- N6: kematian suami/istri (pemohon = pasangan yang ditinggalkan)
(NULL, 'SN6', 'Surat Keterangan Kematian Suami/Istri (N6)', 'id',
$tpl${{kop_surat}}
<div style="text-align:center"><b><u>SURAT KETERANGAN KEMATIAN SUAMI/ISTRI</u></b><br>Nomor: {{nomor_surat}}<br><i>Lampiran Model N6</i></div>$tpl$ || pembuka || $tpl$
<table style="margin-left:20px">
<tr><td>Nama</td><td>: {{nama_almarhum}}</td></tr>
<tr><td>NIK</td><td>: {{nik_almarhum}}</td></tr>
<tr><td>Tempat/Tanggal Lahir</td><td>: {{ttl_almarhum}}</td></tr>
<tr><td>Agama</td><td>: {{agama_almarhum}}</td></tr>
<tr><td>Alamat terakhir</td><td>: {{alamat_almarhum}}</td></tr>
</table>
<p style="text-align:justify">telah meninggal dunia pada hari/tanggal <b>{{tanggal_meninggal}}</b> di {{tempat_meninggal}}, dan semasa hidupnya adalah <b>{{hubungan_almarhum}}</b> dari:</p>
<table style="margin-left:20px">
<tr><td>Nama</td><td>: {{nama}}</td></tr>
<tr><td>NIK</td><td>: {{nik}}</td></tr>
<tr><td>Tempat/Tanggal Lahir</td><td>: {{tempat_tanggal_lahir}}</td></tr>
<tr><td>Agama</td><td>: {{agama}}</td></tr>
<tr><td>Pekerjaan</td><td>: {{pekerjaan}}</td></tr>
<tr><td>Alamat</td><td>: {{alamat}}, {{wilayah}}</td></tr>
</table>
<p style="text-align:justify">Sejak kematian tersebut yang bersangkutan berstatus <b>{{status_kawin}}</b> dan belum menikah kembali. Surat keterangan ini dibuat sebagai kelengkapan persyaratan pernikahan.</p>
<p style="text-align:justify">Demikian surat keterangan ini dibuat dengan sebenarnya untuk dipergunakan sebagaimana mestinya.</p>$tpl$ || ttd,
'[{"kode":"nama_almarhum","label":"Nama suami/istri yang meninggal","tipe":"text","wajib":true},{"kode":"hubungan_almarhum","label":"Hubungan (suami / istri)","tipe":"text","wajib":true},{"kode":"nik_almarhum","label":"NIK yang meninggal","tipe":"text","wajib":false},{"kode":"ttl_almarhum","label":"Tempat/tanggal lahir yang meninggal","tipe":"text","wajib":false},{"kode":"agama_almarhum","label":"Agama yang meninggal","tipe":"text","wajib":false},{"kode":"alamat_almarhum","label":"Alamat terakhir","tipe":"text","wajib":true},{"kode":"tanggal_meninggal","label":"Tanggal meninggal","tipe":"date","wajib":true},{"kode":"tempat_meninggal","label":"Tempat meninggal","tipe":"text","wajib":true}]',
fmt_nomor);
END $$;
