package penduduk

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"os"
	"testing"
)

func TestBeriWatermark(t *testing.T) {
	im := image.NewRGBA(image.Rect(0, 0, 640, 400))
	for i := range im.Pix {
		im.Pix[i] = 255
	}
	im.Set(0, 0, color.White)
	var b bytes.Buffer
	jpeg.Encode(&b, im, nil)
	out, err := beriWatermark(b.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	dec, err := jpeg.Decode(bytes.NewReader(out))
	if err != nil {
		t.Fatal(err)
	}
	gelap := 0
	for y := 0; y < 400; y++ {
		for x := 0; x < 640; x++ {
			if r, _, _, _ := dec.At(x, y).RGBA(); r>>8 < 245 {
				gelap++
			}
		}
	}
	if gelap < 500 {
		t.Fatalf("watermark tidak terlihat: %d piksel", gelap)
	}
	if p := os.Getenv("WM_OUT"); p != "" {
		os.WriteFile(p, out, 0o644)
	}
}
