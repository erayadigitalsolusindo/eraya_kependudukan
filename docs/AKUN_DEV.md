# Akun untuk pengembangan lokal

> Hanya untuk mesin dev. **Ganti semua password sebelum produksi.**

| Peran | Username | Password | Keterangan |
|---|---|---|---|
| **Super Admin (platform)** | `admin` | `admin123` | Nilai bawaan `ADMIN_USERNAME` / `ADMIN_PASSWORD` di [.env.example](../.env.example). Dibuat otomatis saat DB masih kosong. Bisa memilih desa mana pun (pemilih desa di navbar) dan mengelola menu **Desa**. |
| Administrator desa ("Desa Dua") | `admin2` | `rahasia123` | Dibuat lewat menu **Desa** saat pengujian. Hanya melihat data Desa Dua. |
| Akun uji lain (Desa Dua) | `petugas1`, `mgr1` | lihat skrip uji | Dibuat oleh skrip uji pengguna; boleh dihapus/dinonaktifkan di menu **Pengguna**. |

Desa "Desa Contoh" (id 1) berisi data awal; belum punya administrator desa — buat lewat Super Admin → menu **Pengguna** setelah memilih desa tersebut.

Cara masuk: `http://localhost:5173/login` (frontend) — API di `http://localhost:8080`.
