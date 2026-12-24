#!/usr/bin/env python3
"""Beri pas foto dummy (avatar inisial berwarna, dibuat dengan Pillow) ke warga yang menjabat di Struktur Organisasi.

    python scripts/seed_foto_struktur.py [--desa 1] [--semua]
Hanya warga yang belum punya foto; --semua menimpa juga yang sudah ada.
"""
import argparse
import io
import json
import random
import sys
import urllib.error
import urllib.request

from PIL import Image, ImageDraw, ImageFont

ap = argparse.ArgumentParser()
ap.add_argument("--api", default="http://localhost:8080/api/v1")
ap.add_argument("--user", default="admin")
ap.add_argument("--password", default="admin123")
ap.add_argument("--desa", type=int, default=1)
ap.add_argument("--semua", action="store_true")
args = ap.parse_args()
tok = None


def call(method, path, body=None, raw=None, ctype="application/json"):
    data = raw if raw is not None else (json.dumps(body).encode() if body is not None else None)
    req = urllib.request.Request(args.api + path, data=data, method=method)
    req.add_header("Content-Type", ctype)
    if tok:
        req.add_header("Authorization", "Bearer " + tok)
        req.add_header("X-Desa-ID", str(args.desa))
    try:
        with urllib.request.urlopen(req) as r:
            b = r.read()
            return r.status, (json.loads(b) if b and r.headers.get_content_type() == "application/json" else b)
    except urllib.error.HTTPError as e:
        return e.code, e.read().decode()


code, res = call("POST", "/auth/login", {"username": args.user, "password": args.password})
if code != 200:
    sys.exit(f"login gagal: {code} {res}")
tok = res["access_token"]

WARNA_L = [(37, 99, 235), (14, 116, 144), (79, 70, 229), (3, 105, 161), (30, 64, 175)]
WARNA_P = [(219, 39, 119), (192, 38, 211), (225, 29, 72), (147, 51, 234), (234, 88, 12)]


def font(size):
    for f in ("arialbd.ttf", "DejaVuSans-Bold.ttf", "arial.ttf"):
        try:
            return ImageFont.truetype(f, size)
        except OSError:
            pass
    return ImageFont.load_default()


def avatar(nama, jk, seed):
    rnd = random.Random(seed)
    w = rnd.choice(WARNA_P if jk == "P" else WARNA_L)
    s = 256
    im = Image.new("RGB", (s, s), w)
    d = ImageDraw.Draw(im)
    # gradasi sederhana + siluet kepala/bahu agar tampak seperti pas foto
    for y in range(s):
        k = y / s
        d.line([(0, y), (s, y)], fill=tuple(int(c * (1 - 0.35 * k)) for c in w))
    kulit = rnd.choice([(224, 172, 140), (198, 134, 99), (241, 194, 161), (172, 112, 80)])
    d.ellipse([s * .22, s * .72, s * .78, s * 1.3], fill=(250, 250, 250))
    d.ellipse([s * .34, s * .22, s * .66, s * .62], fill=kulit)
    d.pieslice([s * .32, s * .16, s * .68, s * .52], 180, 360, fill=(40, 30, 28))
    ini = "".join(x[0] for x in nama.split()[:2]).upper()
    f = font(34)
    tw = d.textlength(ini, font=f)
    d.text(((s - tw) / 2, s - 52), ini, fill=w, font=f)
    out = io.BytesIO()
    im.save(out, "JPEG", quality=85)
    return out.getvalue()


code, st = call("GET", "/struktur?riwayat=1")
if code != 200:
    sys.exit(f"gagal membaca struktur: {code} {st}")
sudah = {a["penduduk_id"] for a in st["anggota"] if a["ada_foto"]}
target = {}
for a in st["anggota"]:
    if a["penduduk_id"] and (args.semua or a["penduduk_id"] not in sudah):
        target[a["penduduk_id"]] = a
n = 0
for pid, a in target.items():
    code, res = call("PUT", f"/penduduk/{pid}/foto", raw=avatar(a["nama"], a["jk"], pid), ctype="image/jpeg")
    if code >= 300:
        print("  lewati", a["nama"], code, str(res)[:100])
    else:
        n += 1
print(f"selesai: {n} foto dummy dipasang")
