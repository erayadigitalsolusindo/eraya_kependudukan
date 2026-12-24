package penduduk

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	_ "image/png" // dekoder untuk image.Decode
	"math"

	xdraw "golang.org/x/image/draw"
	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/f64"
	"golang.org/x/image/math/fixed"
	_ "golang.org/x/image/webp" // dekoder untuk image.Decode
)

const teksWatermark = "DIGITAL"

// beriWatermark membubuhkan watermark tipis, miring, berulang renggang di atas gambar dan
// mengembalikan JPEG baru. Berkas tersimpan tidak diubah; ini hanya untuk tampilan.
func beriWatermark(src []byte) ([]byte, error) {
	img, _, err := image.Decode(bytes.NewReader(src))
	if err != nil {
		return nil, err
	}
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	out := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.Draw(out, out.Bounds(), img, b.Min, draw.Src)

	ukuran := math.Max(16, math.Round(float64(min(w, h))/9))
	ft, err := opentype.Parse(gobold.TTF)
	if err != nil {
		return nil, err
	}
	face, err := opentype.NewFace(ft, &opentype.FaceOptions{Size: ukuran, DPI: 72, Hinting: font.HintingNone})
	if err != nil {
		return nil, err
	}
	defer face.Close()

	// Satu ubin teks (alfa saja), lalu disalin berputar ke seluruh gambar.
	lebar := font.MeasureString(face, teksWatermark).Ceil()
	tinggi := int(ukuran * 1.4)
	ubin := image.NewRGBA(image.Rect(0, 0, lebar+4, tinggi))
	d := &font.Drawer{
		Dst:  ubin,
		Src:  image.NewUniform(color.NRGBA{90, 90, 90, 51}), // ~20% seperti di klien
		Face: face,
		Dot:  fixed.P(2, int(ukuran*1.05)),
	}
	d.DrawString(teksWatermark)

	dx := float64(lebar) * 1.9
	dy := ukuran * 3.2
	r := math.Hypot(float64(w), float64(h)) / 2
	cos, sin := math.Cos(-math.Pi/6), math.Sin(-math.Pi/6)
	cx, cy := float64(w)/2, float64(h)/2
	hw, hh := float64(ubin.Bounds().Dx())/2, float64(ubin.Bounds().Dy())/2
	baris := 0
	for y := -r; y <= r; y, baris = y+dy, baris+1 {
		geser := 0.0
		if baris%2 == 1 {
			geser = dx / 2
		}
		for x := -r - geser; x <= r; x += dx {
			// titik pusat ubin pada ruang putar -> ruang gambar
			px, py := cx+x*cos-y*sin, cy+x*sin+y*cos
			if px < -float64(lebar) || py < -float64(tinggi) || px > float64(w)+float64(lebar) || py > float64(h)+float64(tinggi) {
				continue
			}
			// peta dari ubin ke gambar: putar sekitar pusat ubin lalu pindahkan ke (px,py)
			aff := f64.Aff3{
				cos, -sin, px - hw*cos + hh*sin,
				sin, cos, py - hw*sin - hh*cos,
			}
			xdraw.BiLinear.Transform(out, aff, ubin, ubin.Bounds(), xdraw.Over, nil)
		}
	}

	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, out, &jpeg.Options{Quality: 90}); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
