package platform

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"strings"
	"time"
)

// Gotenberg mengubah HTML menjadi PDF lewat layanan Gotenberg (Chromium headless). Kosong URL = nonaktif.
type Gotenberg struct {
	URL  string
	HTTP *http.Client
}

func NewGotenberg(url string) *Gotenberg {
	return &Gotenberg{URL: strings.TrimRight(url, "/"), HTTP: &http.Client{Timeout: 60 * time.Second}}
}

func (g *Gotenberg) Enabled() bool { return g != nil && g.URL != "" }

var ErrPDFDisabled = errors.New("pdf renderer not configured")

// HTMLToPDF mengirim dokumen HTML (lengkap dengan @page) dan mengembalikan byte PDF.
func (g *Gotenberg) HTMLToPDF(ctx context.Context, html string) ([]byte, error) {
	if !g.Enabled() {
		return nil, ErrPDFDisabled
	}
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	h := make(textproto.MIMEHeader)
	h.Set("Content-Disposition", `form-data; name="files"; filename="index.html"`)
	h.Set("Content-Type", "text/html")
	part, err := mw.CreatePart(h)
	if err != nil {
		return nil, err
	}
	if _, err := part.Write([]byte(html)); err != nil {
		return nil, err
	}
	mw.WriteField("preferCssPageSize", "true") // ukuran & margin dari CSS @page
	mw.WriteField("printBackground", "true")
	if err := mw.Close(); err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, g.URL+"/forms/chromium/convert/html", &buf)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", mw.FormDataContentType())
	resp, err := g.HTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 32<<20))
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("gotenberg %d: %s", resp.StatusCode, truncate(string(body), 200))
	}
	return body, nil
}

func truncate(s string, n int) string {
	if len(s) > n {
		return s[:n]
	}
	return s
}
