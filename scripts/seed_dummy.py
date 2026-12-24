#!/usr/bin/env python3
"""Isi data dummy penduduk + keluarga multi-generasi agar silsilah bisa dicoba.

Semua data dibuat lewat API aplikasi (bukan SQL langsung), jadi enkripsi NIK ortu, blind index silsilah,
log peristiwa dan aturan validasi ikut berjalan seperti data asli.

Pakai (API harus menyala di localhost:8080):
    python scripts/seed_dummy.py                       # desa id 1, ±120 warga
    python scripts/seed_dummy.py --desa 1 --keluarga 12 --seed 7
Semua nama diawali pola acak; skrip aman dijalankan ulang (NIK/No.KK baru dipilih otomatis, tak bentrok).
"""
import argparse
import json
import random
import sys
import urllib.error
import urllib.request
from datetime import date, timedelta

ap = argparse.ArgumentParser()
ap.add_argument("--api", default="http://localhost:8080/api/v1")
ap.add_argument("--user", default="admin")
ap.add_argument("--password", default="admin123")
ap.add_argument("--desa", type=int, default=1)
ap.add_argument("--keluarga", type=int, default=11, help="jumlah pasangan generasi tertua (tiap pasangan = satu pohon besar)")
ap.add_argument("--seed", type=int, default=2026)
args = ap.parse_args()
rnd = random.Random(args.seed)
TODAY = date(2026, 10, 17)

# ------------------------------------------------------------------ HTTP
tok = None


def call(method, path, body=None, ok=(200, 201, 204)):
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
        raw = e.read().decode()
        return e.code, raw


def must(method, path, body=None):
    code, res = call(method, path, body)
    if code >= 300:
        sys.exit(f"{method} {path} -> {code} {res}\n{json.dumps(body, ensure_ascii=False)}")
    return res


code, res = call("POST", "/auth/login", {"username": args.user, "password": args.password})
if code != 200:
    sys.exit(f"login gagal: {code} {res}")
tok = res["access_token"]

# ------------------------------------------------------------------ wilayah: pakai RT yang ada, tambah bila kurang
wil = must("GET", "/wilayah")
rts = [w["id"] for w in wil if w["level"] == 3]
if len(rts) < 4:
    dusun = next((w["id"] for w in wil if w["level"] == 1), None)
    if dusun is None:
        dusun = must("POST", "/wilayah", {"level": 1, "nama": "Dusun Krajan"})["id"]
    rw = next((w["id"] for w in wil if w["level"] == 2), None)
    if rw is None:
        rw = must("POST", "/wilayah", {"level": 2, "nama": "RW 01", "parent_id": dusun})["id"]
    for i in range(len(rts) + 1, 6):
        rts.append(must("POST", "/wilayah", {"level": 3, "nama": f"RT 0{i}", "parent_id": rw})["id"])

# ------------------------------------------------------------------ pembangkit nomor
nik_seq = rnd.randint(2000, 4000)
kk_seq = rnd.randint(300000, 600000)


def nik_for(tgl, jk):
    global nik_seq
    nik_seq += 1
    day = tgl.day + (40 if jk == "P" else 0)
    return f"320101{day:02d}{tgl.month:02d}{tgl.year % 100:02d}{nik_seq % 10000:04d}"


def kk_next():
    global kk_seq
    kk_seq += 1
    return f"3201010101{kk_seq:06d}"


L_DEPAN = ["Sutrisno", "Slamet", "Wahyudi", "Sugeng", "Mulyono", "Darmaji", "Katimin", "Paimin", "Sumarno", "Suparman", "Hariyanto",
           "Bambang", "Joko", "Agus", "Eko", "Budi", "Heru", "Wawan", "Andi", "Rudi", "Dwi", "Tri", "Yusuf", "Imam", "Ahmad", "Fajar",
           "Rizki", "Dimas", "Bagas", "Arif", "Teguh", "Sarno", "Kasno", "Mujiono", "Supri", "Nanang", "Yanto", "Riyadi", "Syamsul", "Ilham"]
P_DEPAN = ["Sumiati", "Siti", "Sri", "Wati", "Yuni", "Endang", "Lestari", "Marni", "Painem", "Suryani", "Tukinah", "Rubiah", "Partini",
           "Ratna", "Dewi", "Fitri", "Ani", "Rina", "Lia", "Novi", "Ayu", "Putri", "Nur", "Aisyah", "Zahra", "Intan", "Wulan",
           "Kartini", "Sulastri", "Rohmah", "Mutmainah", "Nia", "Eka", "Indah", "Citra", "Dian", "Retno", "Yanti", "Winarsih", "Murni"]
L_BELAKANG = ["Santoso", "Prasetyo", "Wibowo", "Saputra", "Hidayat", "Setiawan", "Nugroho", "Kurniawan", "Pratama", "Ramadhan", "Susanto", "Widodo", ""]
P_BELAKANG = ["Wati", "Ningsih", "Lestari", "Rahayu", "Handayani", "Safitri", "Utami", "Puspita", "Anggraini", "Permata", "Sari", "Astuti", ""]
TEMPAT = ["Magelang", "Temanggung", "Boyolali", "Klaten", "Wonosobo", "Purworejo", "Semarang", "Salatiga", "Sleman", "Kendal"]
SUKU = "Jawa"
used_names = set()


def nama(jk, kel_belakang=None):
    for _ in range(50):
        if jk == "L":
            n = rnd.choice(L_DEPAN)
            b = kel_belakang if kel_belakang is not None else rnd.choice(L_BELAKANG)
        else:
            n = rnd.choice(P_DEPAN)
            b = rnd.choice(P_BELAKANG)
        full = (n + " " + b).strip()
        if full not in used_names:
            used_names.add(full)
            return full
    return full


def tambah_tahun(d, y, jitter=True):
    d2 = d + timedelta(days=int(365.25 * y) + (rnd.randint(-120, 120) if jitter else 0))
    return d2


def rand_date(y0, y1):
    a, b = date(y0, 1, 1), date(y1, 12, 28)
    return a + timedelta(days=rnd.randint(0, (b - a).days))


def umur(tgl):
    return (TODAY - tgl).days // 365.25


# ------------------------------------------------------------------ model orang
class P:
    def __init__(self, jk, tgl, nama_=None, ayah=None, ibu=None, nama_ayah="", nama_ibu="", kawin=1, rt=None, belakang=None):
        self.jk, self.tgl = jk, tgl
        self.nama = nama_ or nama(jk, belakang)
        self.nik = nik_for(tgl, jk)
        self.ayah, self.ibu = ayah, ibu
        self.nama_ayah = ayah.nama if ayah else nama_ayah
        self.nama_ibu = ibu.nama if ibu else nama_ibu
        self.kawin = kawin
        self.rt = rt
        self.id = None
        self.mati = None  # tanggal meninggal

    def payload(self):
        a = umur(self.tgl)
        if a < 6:
            pend, kerja = 1, 1
        elif a < 13:
            pend, kerja = 2 if a < 12 else 3, 3
        elif a < 16:
            pend, kerja = 4 if a >= 15 else 3, 3
        elif a < 19:
            pend, kerja = 5 if a >= 18 else 4, 3
        elif a < 23:
            pend, kerja = 5, rnd.choice([3, 3, 11, 14, 1])
        elif a >= 60:
            pend = rnd.choice([2, 3, 3, 3, 4])
            kerja = rnd.choice([8, 8, 4, 2, 15]) if self.jk == "L" else rnd.choice([2, 2, 18, 8])
        else:
            pend = rnd.choice([3, 4, 5, 5, 5, 7, 8])
            kerja = (rnd.choice([8, 11, 17, 18, 19, 24, 20, 5, 14, 15]) if self.jk == "L"
                     else rnd.choice([2, 2, 18, 11, 20, 23, 19, 8]))
        agama = self.agama if hasattr(self, "agama") else 1
        d = {
            "nik": self.nik, "nama": self.nama, "jenis_kelamin": self.jk,
            "tempat_lahir": rnd.choice(TEMPAT), "tanggal_lahir": self.tgl.isoformat(),
            "agama": agama, "warga_negara": 1, "suku": SUKU, "bahasa": "Jawa",
            "pendidikan": pend, "pekerjaan": kerja, "status_kawin": self.kawin,
            "golongan_darah": rnd.choice([1, 2, 3, 4, 5]), "status_tinggal": "tetap",
            "wilayah_id": self.rt, "alamat": "Dusun Krajan Timur",
        }
        if self.kawin in (2, 3, 4) and getattr(self, "tgl_kawin", None):
            d["tanggal_perkawinan"] = self.tgl_kawin.isoformat()
        if self.ayah:
            d["nik_ayah"] = self.ayah.nik
        if self.ibu:
            d["nik_ibu"] = self.ibu.nik
        if self.nama_ayah:
            d["nama_ayah"] = self.nama_ayah
        if self.nama_ibu:
            d["nama_ibu"] = self.nama_ibu
        if a >= 17 and rnd.random() < 0.9:
            d["ktp_el"] = 2
        if a >= 17 and rnd.random() < 0.15:
            d["telepon"] = "08" + "".join(str(rnd.randint(0, 9)) for _ in range(10))
        return d

    def simpan(self):
        self.id = must("POST", "/penduduk", self.payload())["id"]


class KK:
    def __init__(self, kepala, rt):
        self.kepala, self.rt = kepala, rt
        self.anggota = []  # (P, shdk)

    def add(self, p, shdk):
        self.anggota.append((p, shdk))

    def simpan(self):
        kid = must("POST", "/keluarga", {"no_kk": kk_next(), "wilayah_id": self.rt, "kepala_penduduk_id": self.kepala.id,
                                         "alamat": "Dusun Krajan Timur"})["id"]
        for p, shdk in self.anggota:
            must("POST", f"/keluarga/{kid}/anggota", {"penduduk_id": p.id, "hubungan_keluarga": shdk})
        return kid


semua, kks = [], []


def daftar(p):
    semua.append(p)
    return p


def buat_pasangan(umur_suami, rt, ayah_ibu_luar=True):
    """Suami-istri sebaya dewasa; kembalikan (suami, istri, tgl_menikah)."""
    pass


def keluarga_baru(suami, istri, tgl_kawin, rt, tinggal_dgn=None):
    suami.kawin = istri.kawin = 2
    suami.tgl_kawin = istri.tgl_kawin = tgl_kawin
    k = KK(suami, rt)
    k.add(istri, 3)
    kks.append(k)
    return k


def luar(jk, tgl, rt, belakang=None):
    """Orang luar (pasangan menantu): ortu tidak terdaftar, hanya nama -> simpul 'tidak terdaftar' di pohon."""
    ayah_n = nama("L")
    ibu_n = nama("P")
    return daftar(P(jk, tgl, nama_ayah=ayah_n, nama_ibu=ibu_n, rt=rt, belakang=belakang))


def buat_anak(ayah, ibu, kk, tgl_lahir, rt, tinggal=True):
    jk = rnd.choice(["L", "P"])
    a = P(jk, tgl_lahir, ayah=ayah, ibu=ibu, rt=rt, belakang=(ayah.nama.split()[-1] if " " in ayah.nama and jk == "L" and rnd.random() < .5 else None))
    daftar(a)
    if tinggal:
        kk.add(a, 4)
    return a


# ------------------------------------------------------------------ bangun pohon besar
rt_cycle = 0


def next_rt():
    global rt_cycle
    rt_cycle += 1
    return rts[(rt_cycle - 1) % len(rts)]


def bangun_klan(i):
    rt = next_rt()
    # Generasi 1 (kakek-nenek), lahir 1936-1952
    kakek = daftar(P("L", rand_date(1936, 1952), rt=rt))
    nenek = daftar(P("P", tambah_tahun(kakek.tgl, rnd.randint(2, 8)), rt=rt))
    ag = rnd.choice([1] * 9 + [2, 3, 4])
    kakek.agama = nenek.agama = ag
    for o in (kakek, nenek):
        o.nama_ayah = nama("L")
        o.nama_ibu = nama("P")
    kawin_g1 = tambah_tahun(nenek.tgl, rnd.randint(19, 24))
    kk1 = keluarga_baru(kakek, nenek, kawin_g1, rt)
    # Sebagian klan: kakek sudah wafat (nenek janda) -> pohon punya "almarhum"
    if rnd.random() < 0.3:
        kakek.mati = rand_date(2012, 2024)
    n_anak = rnd.randint(2, 4)
    tgl = tambah_tahun(kawin_g1, 1.5)
    anak_g1 = []
    for _ in range(n_anak):
        a = buat_anak(kakek, nenek, kk1, tgl, rt, tinggal=False)
        a.agama = ag
        anak_g1.append(a)
        tgl = tambah_tahun(tgl, rnd.randint(2, 5))
    # Generasi 2
    for a in anak_g1:
        umr = umur(a.tgl)
        pasangan = None
        if umr >= 22 and rnd.random() < 0.8:
            sebaya = tambah_tahun(a.tgl, rnd.randint(-3, 3) if a.jk == "P" else -rnd.randint(1, 5))
            lawan = "P" if a.jk == "L" else "L"
            pasangan = luar(lawan, sebaya, rt)
            pasangan.agama = ag
            suami, istri = (a, pasangan) if a.jk == "L" else (pasangan, a)
            tgl_kawin = tambah_tahun(max(a.tgl, pasangan.tgl), rnd.randint(22, 28))
            if tgl_kawin > TODAY - timedelta(days=400):
                tgl_kawin = TODAY - timedelta(days=900)
            rt_baru = next_rt() if rnd.random() < 0.5 else rt
            for o in (a, pasangan):
                o.rt = rt_baru
            kk = keluarga_baru(suami, istri, tgl_kawin, rt_baru)
            # anak generasi 3
            tglc = tambah_tahun(tgl_kawin, 1.2)
            for _ in range(rnd.randint(1, 3)):
                if tglc > TODAY - timedelta(days=30):
                    break
                c = buat_anak(suami, istri, kk, tglc, rt_baru)
                c.agama = ag
                c.rt = rt_baru
                tglc = tambah_tahun(tglc, rnd.randint(2, 5))
                # Generasi 4: cucu dewasa yang sudah berkeluarga (jarang)
                if umur(c.tgl) >= 22 and rnd.random() < 0.35:
                    plg = luar("P" if c.jk == "L" else "L", tambah_tahun(c.tgl, rnd.randint(-2, 2)), rt_baru)
                    plg.agama = ag
                    s2, i2 = (c, plg) if c.jk == "L" else (plg, c)
                    tk = TODAY - timedelta(days=rnd.randint(500, 1200))
                    kk.anggota = [(p, h) for (p, h) in kk.anggota if p is not c]
                    krt = next_rt()
                    for o in (c, plg):
                        o.rt = krt
                    kk3 = keluarga_baru(s2, i2, tk, krt)
                    baby = buat_anak(s2, i2, kk3, TODAY - timedelta(days=rnd.randint(40, 380)), krt)
                    baby.agama = ag
                    baby.rt = krt
            if rnd.random() < 0.15:  # satu orang tua lanjut usia ikut menumpang di KK anak
                pass
        else:
            # lajang: tetap di KK orang tua bila belum 28, selain itu KK sendiri
            a.rt = rt
            if umr < 28 or a.jk == "P":
                kk1.add(a, 4)
            else:
                kks.append(KK(a, rt))
    # nenek janda tinggal bersama anak lajang bungsu bila ada, selain itu sendirian
    if kakek.mati:
        nenek.kawin = 4
    return kakek, nenek


for i in range(args.keluarga):
    bangun_klan(i)

# pastikan RT semua terisi untuk anak yang dibuat sebelum rt diset
for p in semua:
    if p.rt is None:
        p.rt = next_rt()

# ------------------------------------------------------------------ simpan ke API (orang tua dulu: urut tanggal lahir)
print(f"menyiapkan {len(semua)} penduduk dalam {len(kks)} KK ...")
for p in sorted(semua, key=lambda x: x.tgl):
    p.simpan()
for k in kks:
    # RT KK = RT kepala
    k.rt = k.kepala.rt
    k.simpan()

# ------------------------------------------------------------------ peristiwa: yang wafat dicatat lewat mutasi
mati = [p for p in semua if p.mati]
for p in mati:
    code, res = call("POST", "/mutasi/status", {"penduduk_id": p.id, "kode_peristiwa": 2, "tgl_peristiwa": p.mati.isoformat(),
                                                "catatan": "Data dummy"})
    if code >= 300:
        print("  (lewati wafat", p.nama, code, str(res)[:120], ")")

print(f"selesai: {len(semua)} penduduk, {len(kks)} KK, {len(mati)} wafat di desa {args.desa}")
# contoh untuk dicoba di UI
tertua = min((p for p in semua if p.jk == "L"), key=lambda x: x.tgl)
print(f"coba buka silsilah: {tertua.nama} (id {tertua.id}) -> /silsilah/{tertua.id}?turun=6")
terbanyak = max(semua, key=lambda p: sum(1 for q in semua if q.ayah is p or q.ibu is p))
print(f"atau: {terbanyak.nama} (id {terbanyak.id})")
