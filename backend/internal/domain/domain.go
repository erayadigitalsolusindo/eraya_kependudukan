// Package domain berisi konstanta domain kependudukan yang dipakai lintas modul.
package domain

import "regexp"

// ReDigits16 memvalidasi NIK dan No. KK (16 digit).
var ReDigits16 = regexp.MustCompile(`^[0-9]{16}$`)

// SHDK: status hubungan dalam keluarga.
const (
	SHDKKepala  = 1
	SHDKLainnya = 11
)

// Peristiwa penduduk (log_penduduk.kode_peristiwa).
const (
	PLahir        = 1
	PMati         = 2
	PPindahKeluar = 3
	PHilang       = 4
	PPindahMasuk  = 5
	PPergi        = 6
)

// Peristiwa keluarga (log_keluarga.kode_peristiwa).
const (
	PKKeluargaBaru   = 1
	PKAnggotaMasuk   = 2
	PKAnggotaKeluar  = 3
	PKKepalaBerganti = 4
	PKPindahWilayah  = 5
	PKKepalaMati     = 6
	PKKepalaPindah   = 7
	PKKepalaHilang   = 8
	PKHubunganUbah   = 9  // SHDK anggota berubah (detail: dari/ke)
	PKNoKKUbah       = 10 // nomor KK berubah (detail: dari/ke)
	PKPecah          = 11 // sebagian anggota dipecah ke KK baru (detail: ke/no_kk/jumlah)
	PKGabung         = 12 // KK lain digabung ke KK ini (detail: dari/no_kk/jumlah)
)
