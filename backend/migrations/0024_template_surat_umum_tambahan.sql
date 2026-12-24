-- 0024: template surat bawaan tambahan — pindah/domisili baru, janda/duda, ahli waris, kehilangan, kelakuan baik, beda identitas.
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
<tr><td>No. Kartu Keluarga</td><td>: {{no_kk}}</td></tr>
<tr><td>Tempat/Tanggal Lahir</td><td>: {{tempat_tanggal_lahir}}</td></tr>
<tr><td>Jenis Kelamin</td><td>: {{jenis_kelamin}}</td></tr>
<tr><td>Agama</td><td>: {{agama}}</td></tr>
<tr><td>Status Perkawinan</td><td>: {{status_kawin}}</td></tr>
<tr><td>Pekerjaan</td><td>: {{pekerjaan}}</td></tr>
<tr><td>Alamat</td><td>: {{alamat}}, {{wilayah}}</td></tr>
</table>$tpl$;
    penutup text := $tpl$
<p style="text-align:justify">Demikian surat keterangan ini dibuat dengan sebenarnya untuk dipergunakan sebagaimana mestinya.</p>$tpl$;
    fmt_nomor text := '{urut:3}/{kode}/{desa}/{bulan_romawi}/{tahun}';
BEGIN
INSERT INTO surat_template (desa_id, kode, nama, bahasa, html, isian, format_nomor) VALUES

(NULL, 'SKPN', 'Surat Keterangan Pindah', 'id',
$tpl${{kop_surat}}
<div style="text-align:center"><b><u>SURAT KETERANGAN PINDAH</u></b><br>Nomor: {{nomor_surat}}</div>$tpl$ || pembuka || identitas || $tpl$
<p style="text-align:justify">Yang bersangkutan adalah penduduk Desa {{nama_desa}} dan bermaksud pindah ke:</p>
<table style="margin-left:20px">
<tr><td>Alamat tujuan</td><td>: {{alamat_tujuan}}</td></tr>
<tr><td>Desa/Kelurahan</td><td>: {{desa_tujuan}}</td></tr>
<tr><td>Kecamatan/Kabupaten</td><td>: {{kecamatan_tujuan}}</td></tr>
<tr><td>Alasan pindah</td><td>: {{alasan_pindah}}</td></tr>
<tr><td>Jumlah pengikut</td><td>: {{jumlah_pengikut}} orang</td></tr>
</table>
<p style="text-align:justify">Surat keterangan ini digunakan sebagai pengantar pengurusan surat pindah di Dinas Kependudukan dan Pencatatan Sipil.</p>$tpl$ || penutup || ttd,
'[{"kode":"alamat_tujuan","label":"Alamat tujuan","tipe":"textarea","wajib":true},{"kode":"desa_tujuan","label":"Desa/kelurahan tujuan","tipe":"text","wajib":true},{"kode":"kecamatan_tujuan","label":"Kecamatan/kabupaten tujuan","tipe":"text","wajib":true},{"kode":"alasan_pindah","label":"Alasan pindah","tipe":"text","wajib":true},{"kode":"jumlah_pengikut","label":"Jumlah pengikut","tipe":"number","wajib":false}]',
fmt_nomor),

(NULL, 'SKJD', 'Surat Keterangan Janda/Duda', 'id',
$tpl${{kop_surat}}
<div style="text-align:center"><b><u>SURAT KETERANGAN JANDA/DUDA</u></b><br>Nomor: {{nomor_surat}}</div>$tpl$ || pembuka || identitas || $tpl$
<p style="text-align:justify">Yang bersangkutan berstatus <b>{{status_kawin}}</b> karena {{sebab_status}}, dan hingga saat ini belum menikah kembali. Surat keterangan ini diberikan untuk keperluan: <b>{{keperluan}}</b>.</p>$tpl$ || penutup || ttd,
'[{"kode":"sebab_status","label":"Sebab (mis. ditinggal meninggal suami/istri, cerai)","tipe":"text","wajib":true},{"kode":"keperluan","label":"Keperluan","tipe":"text","wajib":true}]',
fmt_nomor),

(NULL, 'SKAW', 'Surat Keterangan Ahli Waris', 'id',
$tpl${{kop_surat}}
<div style="text-align:center"><b><u>SURAT KETERANGAN AHLI WARIS</u></b><br>Nomor: {{nomor_surat}}</div>
<p style="text-align:justify">Yang bertanda tangan di bawah ini {{jabatan_penandatangan}} {{nama_desa}}, Kecamatan {{kecamatan}}, Kabupaten {{kabupaten}}, menerangkan bahwa:</p>
<table style="margin-left:20px">
<tr><td>Nama almarhum/ah</td><td>: {{nama_pewaris}}</td></tr>
<tr><td>Tanggal meninggal</td><td>: {{tanggal_meninggal}}</td></tr>
<tr><td>Alamat terakhir</td><td>: {{alamat_pewaris}}</td></tr>
</table>
<p style="text-align:justify">telah meninggal dunia dan meninggalkan ahli waris sebagai berikut:</p>
<div style="margin-left:20px;white-space:pre-line">{{daftar_ahli_waris}}</div>
<p style="text-align:justify">Surat keterangan ini dibuat berdasarkan keterangan pemohon:</p>$tpl$ || identitas || $tpl$
<p style="text-align:justify">Diberikan untuk keperluan: <b>{{keperluan}}</b>.</p>$tpl$ || penutup || ttd,
'[{"kode":"nama_pewaris","label":"Nama almarhum/ah (pewaris)","tipe":"text","wajib":true},{"kode":"tanggal_meninggal","label":"Tanggal meninggal","tipe":"date","wajib":true},{"kode":"alamat_pewaris","label":"Alamat terakhir pewaris","tipe":"text","wajib":true},{"kode":"daftar_ahli_waris","label":"Daftar ahli waris (satu per baris: nama - hubungan)","tipe":"textarea","wajib":true},{"kode":"keperluan","label":"Keperluan","tipe":"text","wajib":true}]',
fmt_nomor),

(NULL, 'SKHL', 'Surat Keterangan Kehilangan', 'id',
$tpl${{kop_surat}}
<div style="text-align:center"><b><u>SURAT KETERANGAN KEHILANGAN</u></b><br>Nomor: {{nomor_surat}}</div>$tpl$ || pembuka || identitas || $tpl$
<p style="text-align:justify">Berdasarkan keterangan yang bersangkutan, telah kehilangan <b>{{barang_hilang}}</b> pada {{tanggal_hilang}} di {{tempat_hilang}}. Kronologi: {{kronologi}}</p>
<p style="text-align:justify">Surat ini dibuat sebagai pengantar pengurusan laporan kehilangan ke kepolisian dan penggantian dokumen/barang tersebut.</p>$tpl$ || penutup || ttd,
'[{"kode":"barang_hilang","label":"Barang/dokumen yang hilang","tipe":"text","wajib":true},{"kode":"tanggal_hilang","label":"Tanggal kehilangan","tipe":"date","wajib":true},{"kode":"tempat_hilang","label":"Tempat kehilangan","tipe":"text","wajib":true},{"kode":"kronologi","label":"Kronologi singkat","tipe":"textarea","wajib":false}]',
fmt_nomor),

(NULL, 'SKKB', 'Surat Keterangan Berkelakuan Baik', 'id',
$tpl${{kop_surat}}
<div style="text-align:center"><b><u>SURAT KETERANGAN BERKELAKUAN BAIK</u></b><br>Nomor: {{nomor_surat}}</div>$tpl$ || pembuka || identitas || $tpl$
<p style="text-align:justify">Sepanjang pengetahuan kami, yang bersangkutan berkelakuan baik dan tidak pernah terlibat perbuatan melanggar hukum selama tinggal di Desa {{nama_desa}}. Surat keterangan ini diberikan untuk keperluan: <b>{{keperluan}}</b>.</p>$tpl$ || penutup || ttd,
'[{"kode":"keperluan","label":"Keperluan","tipe":"text","wajib":true}]',
fmt_nomor),

(NULL, 'SKBI', 'Surat Keterangan Beda Identitas', 'id',
$tpl${{kop_surat}}
<div style="text-align:center"><b><u>SURAT KETERANGAN BEDA IDENTITAS</u></b><br>Nomor: {{nomor_surat}}</div>$tpl$ || pembuka || identitas || $tpl$
<p style="text-align:justify">Terdapat perbedaan penulisan identitas pada dokumen <b>{{dokumen_berbeda}}</b>, yaitu tertulis <b>{{identitas_dokumen}}</b>, sedangkan data kependudukan yang benar adalah <b>{{identitas_benar}}</b>. Kedua identitas tersebut adalah orang yang sama. Surat keterangan ini diberikan untuk keperluan: <b>{{keperluan}}</b>.</p>$tpl$ || penutup || ttd,
'[{"kode":"dokumen_berbeda","label":"Dokumen yang berbeda (mis. ijazah, BPJS)","tipe":"text","wajib":true},{"kode":"identitas_dokumen","label":"Identitas pada dokumen tersebut","tipe":"text","wajib":true},{"kode":"identitas_benar","label":"Identitas yang benar (sesuai KTP/KK)","tipe":"text","wajib":true},{"kode":"keperluan","label":"Keperluan","tipe":"text","wajib":true}]',
fmt_nomor);
END $$;
