#!/usr/bin/env python3
"""Isi data dummy Struktur Organisasi (pemerintah desa, BPD, LPM, PKK, Karang Taruna, pengurus RW) lewat API.

Pakai (API harus menyala di localhost:8080):
    python scripts/seed_struktur.py
    python scripts/seed_struktur.py --desa 1 --force     # tetap isi walau struktur sudah ada
Anggota ditautkan ke data penduduk bila ada (acak), selain itu hanya nama. Termasuk riwayat pejabat lama (sudah berhenti).
"""
import argparse
import json
import random
import sys
import urllib.error
import urllib.request

ap = argparse.ArgumentParser()
ap.add_argument("--api", default="http://localhost:8080/api/v1")
ap.add_argument("--user", default="admin")
ap.add_argument("--password", default="admin123")
ap.add_argument("--desa", type=int, default=1)
ap.add_argument("--seed", type=int, default=2026)
ap.add_argument("--force", action="store_true")
ap.add_argument("--bagian", choices=["semua", "desa", "rw-rt"], default="semua")
args = ap.parse_args()
rnd = random.Random(args.seed)
tok = None


def call(method, path, body=None):
    data = json.dumps(body).encode() if body is not None else None
    req = urllib.request.Request(args.api + path, data=data, method=method)
    req.add_header("Content-Type", "application/json")
    if tok:
        req.add_header("Authorization", "Bearer " + tok)
        req.add_header("X-Desa-ID", str(args.desa))
    try:
        with urllib.request.urlopen(req) as r:
            raw = r.read()
            return r.status, (json.loads(raw) if raw else None)
    except urllib.error.HTTPError as e:
        return e.code, e.read().decode()


def must(method, path, body=None):
    code, res = call(method, path, body)
    if code >= 300:
        sys.exit(f"{method} {path} -> {code} {res}\n{json.dumps(body, ensure_ascii=False)}")
    return res


code, res = call("POST", "/auth/login", {"username": args.user, "password": args.password})
if code != 200:
    sys.exit(f"login gagal: {code} {res}")
tok = res["access_token"]

ada = must("GET", "/struktur")
if ada.get("unit") and not args.force:
    sys.exit(f"struktur sudah berisi {len(ada['unit'])} unit; pakai --force untuk menambah lagi")

# Warga untuk ditautkan (opsional)
code, pend = call("GET", "/penduduk?per_page=200")
warga = []
if code == 200:
    rows = pend.get("data", pend) if isinstance(pend, dict) else pend
    warga = [(p["id"], p["nama"]) for p in rows if isinstance(p, dict) and "id" in p and "nama" in p]
rnd.shuffle(warga)

NAMA_L = ["Sutrisno", "Slamet Riyadi", "Wahyudi", "Sugeng Hartono", "Mulyono", "Darmaji", "Hariyanto", "Bambang Supriyanto", "Joko Santoso",
          "Agus Setiawan", "Eko Prasetyo", "Budi Utomo", "Heru Nugroho", "Wawan Kurniawan", "Andi Pratama", "Rudi Hidayat", "Teguh Widodo",
          "Arif Rahman", "Imam Syafii", "Fajar Ramadhan", "Dimas Saputra", "Nanang Suryanto", "Yusuf Maulana", "Ilham Hakim"]
NAMA_P = ["Sumiati", "Siti Aminah", "Sri Wahyuni", "Endang Lestari", "Marni Rahayu", "Suryani", "Ratna Dewi", "Fitri Handayani", "Rina Safitri",
          "Novi Anggraini", "Ayu Puspita", "Aisyah Nur", "Wulan Sari", "Kartini", "Sulastri", "Dian Permata", "Retno Utami", "Winarsih", "Murni Astuti"]
pool_l, pool_p = NAMA_L[:], NAMA_P[:]
rnd.shuffle(pool_l)
rnd.shuffle(pool_p)


def orang(jk="L"):
    """Ambil (penduduk_id, nama): utamakan warga nyata, jatuh ke daftar nama bila habis."""
    if warga and rnd.random() < 0.6:
        return warga.pop()
    pool = pool_l if jk == "L" else pool_p
    return (0, pool.pop() if pool else f"Warga {rnd.randint(100, 999)}")


def unit(nama, jenis, parent=0, urut=0, ket=""):
    return must("POST", "/struktur/unit", {"parent_id": parent, "nama": nama, "jenis": jenis, "urut": urut, "keterangan": ket})["id"]


def anggota(uid, jabatan, urut, jk="L", mulai="2023-01-09", berhenti=None, nama=None):
    pid, n = (0, nama) if nama else orang(jk)
    aid = must("POST", "/struktur/anggota", {"unit_id": uid, "penduduk_id": pid, "nama": n, "jabatan": jabatan, "urut": urut, "mulai": mulai})["id"]
    if berhenti:
        must("POST", f"/struktur/anggota/{aid}/berhenti", {"selesai": berhenti})
    return aid


n_unit = n_ang = 0


def u(*a, **k):
    global n_unit
    n_unit += 1
    return unit(*a, **k)


def a(*x, **k):
    global n_ang
    n_ang += 1
    return anggota(*x, **k)


def seed_desa():
    # ------------------------------------------------------------------ Pemerintah Desa
    root = u("Pemerintah Desa", "Pemerintahan", urut=1, ket="Struktur organisasi dan tata kerja pemerintah desa")
    kades = u("Kepala Desa", "Pimpinan", root, 1)
    a(kades, "Kepala Desa", 1, mulai="2022-03-14")
    a(kades, "Kepala Desa", 2, mulai="2016-03-14", berhenti="2022-03-13")  # riwayat periode sebelumnya

    sekdes = u("Sekretariat Desa", "Sekretariat", kades, 1)
    a(sekdes, "Sekretaris Desa", 1, mulai="2022-04-01")
    a(sekdes, "Kaur Tata Usaha dan Umum", 2, mulai="2022-04-01")
    a(sekdes, "Kaur Keuangan", 3, "P", mulai="2022-04-01")
    a(sekdes, "Kaur Perencanaan", 4, "P", mulai="2022-04-01")
    a(sekdes, "Kaur Perencanaan", 5, mulai="2019-02-01", berhenti="2022-03-31")

    kasi = u("Seksi Pelaksana Teknis", "Seksi", kades, 2)
    a(kasi, "Kasi Pemerintahan", 1, mulai="2022-04-01")
    a(kasi, "Kasi Kesejahteraan", 2, "P", mulai="2022-04-01")
    a(kasi, "Kasi Pelayanan", 3, mulai="2022-04-01")

    wil = u("Pelaksana Kewilayahan", "Kewilayahan", kades, 3)
    for i, dsn in enumerate(["Krajan Timur", "Krajan Barat", "Karanganyar", "Tegalrejo"], 1):
        d = u(f"Dusun {dsn}", "Dusun", wil, i)
        a(d, "Kepala Dusun", 1, mulai="2022-04-01")

    # ------------------------------------------------------------------ BPD
    bpd = u("Badan Permusyawaratan Desa (BPD)", "Lembaga", urut=2, ket="Periode 2023-2029")
    a(bpd, "Ketua", 1)
    a(bpd, "Wakil Ketua", 2)
    a(bpd, "Sekretaris", 3, "P")
    a(bpd, "Anggota", 4)
    a(bpd, "Anggota", 5, "P")
    a(bpd, "Anggota", 6)

    # ------------------------------------------------------------------ LPM
    lpm = u("Lembaga Pemberdayaan Masyarakat (LPM)", "Lembaga", urut=3)
    a(lpm, "Ketua", 1)
    a(lpm, "Sekretaris", 2)
    a(lpm, "Bendahara", 3, "P")
    for i, nm in enumerate(["Bidang Pembangunan", "Bidang Ekonomi", "Bidang Sosial Budaya"], 1):
        b = u(nm, "Bidang", lpm, i)
        a(b, "Ketua Bidang", 1)
        a(b, "Anggota", 2, "P")

    # ------------------------------------------------------------------ PKK
    pkk = u("TP PKK Desa", "Lembaga", urut=4, ket="Tim Penggerak Pemberdayaan Kesejahteraan Keluarga")
    a(pkk, "Ketua", 1, "P")
    a(pkk, "Wakil Ketua", 2, "P")
    a(pkk, "Sekretaris", 3, "P")
    a(pkk, "Bendahara", 4, "P")
    for i, nm in enumerate(["Pokja I (Penghayatan dan Pengamalan Pancasila)", "Pokja II (Pendidikan dan Keterampilan)",
                            "Pokja III (Pangan, Sandang, Perumahan)", "Pokja IV (Kesehatan dan Lingkungan)"], 1):
        p = u(nm, "Pokja", pkk, i)
        a(p, "Ketua Pokja", 1, "P")
        a(p, "Anggota", 2, "P")

    # ------------------------------------------------------------------ Karang Taruna
    kt = u("Karang Taruna", "Lembaga", urut=5)
    a(kt, "Ketua", 1)
    a(kt, "Wakil Ketua", 2)
    a(kt, "Sekretaris", 3, "P")
    a(kt, "Bendahara", 4, "P")
    for i, nm in enumerate(["Seksi Olahraga", "Seksi Kesenian", "Seksi Kewirausahaan"], 1):
        s = u(nm, "Seksi", kt, i)
        a(s, "Koordinator", 1)
        a(s, "Anggota", 2)



def seed_rw_rt():
    # Tiga RW (tab RW), tiap RW punya seksi; tiga RT per RW sebagai unit tersendiri (tab RT).
    for n in range(1, 4):
        rw = u(f"Pengurus RW 0{n}", "RW", urut=n, ket=f"Pengurus RW 0{n}, periode 2024-2027")
        a(rw, "Ketua RW", 1, mulai="2024-01-15")
        a(rw, "Wakil Ketua", 2, mulai="2024-01-15")
        a(rw, "Sekretaris", 3, "P", mulai="2024-01-15")
        a(rw, "Bendahara", 4, "P", mulai="2024-01-15")
        a(rw, "Ketua RW", 5, mulai="2018-01-15", berhenti="2024-01-14")  # riwayat
        for i, nm in enumerate(["Seksi Keamanan", "Seksi Kebersihan", "Seksi Humas", "Seksi Kesehatan"], 1):
            s = u(nm, "Seksi", rw, i)
            a(s, "Koordinator", 1)
            a(s, "Anggota", 2)
    for n in range(1, 4):
        for r in range(1, 4):
            rt = u(f"RT 0{r} / RW 0{n}", "RT", urut=(n - 1) * 10 + r, ket=f"Rukun Tetangga 0{r}, RW 0{n}")
            a(rt, "Ketua RT", 1, mulai="2024-01-20")
            a(rt, "Sekretaris", 2, "P", mulai="2024-01-20")
            a(rt, "Bendahara", 3, "P", mulai="2024-01-20")
            a(rt, "Seksi Keamanan", 4, mulai="2024-01-20")


if args.bagian in ("semua", "desa"):
    seed_desa()
if args.bagian in ("semua", "rw-rt"):
    seed_rw_rt()

print(f"selesai: {n_unit} unit dan {n_ang} anggota ditambahkan di desa {args.desa}. Buka menu Struktur Organisasi (/struktur).")
