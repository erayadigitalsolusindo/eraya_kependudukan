package tenant

import (
	"context"
	"time"
)

// Zona waktu desa. Indonesia tidak memakai DST, jadi offset tetap sudah tepat dan tidak bergantung pada
// basis data zona waktu (tzdata) di server/kontainer. Nama mengikuti IANA agar dipahami PostgreSQL (`TimeZone`).
const (
	WIB  = "Asia/Jakarta"  // UTC+7
	WITA = "Asia/Makassar" // UTC+8
	WIT  = "Asia/Jayapura" // UTC+9

	DefaultZone = WIB
)

var zones = map[string]*time.Location{
	WIB:  time.FixedZone("WIB", 7*3600),
	WITA: time.FixedZone("WITA", 8*3600),
	WIT:  time.FixedZone("WIT", 9*3600),
}

// Zones: zona yang boleh dipilih desa (urutan tampil).
var Zones = []string{WIB, WITA, WIT}

// ValidZone memeriksa nama zona yang didukung.
func ValidZone(name string) bool { _, ok := zones[name]; return ok }

// Clock adalah sumber waktu aplikasi; tes menggantinya agar tanggal "hari ini" bisa dikunci pada instan tertentu.
var Clock = time.Now

type zoneKey struct{}

// WithZone menyimpan zona waktu desa aktif pada context (dipasang middleware Tenant dari kolom desa.zona_waktu).
func WithZone(ctx context.Context, name string) context.Context {
	return context.WithValue(ctx, zoneKey{}, name)
}

// ZoneName: zona desa pada context, "" bila tidak ada (mis. pekerjaan latar tanpa desa).
func ZoneName(ctx context.Context) string {
	n, _ := ctx.Value(zoneKey{}).(string)
	return n
}

// Location: zona desa pada context; bila tidak ada, DefaultZone (WIB).
func Location(ctx context.Context) *time.Location {
	if l, ok := zones[ZoneName(ctx)]; ok {
		return l
	}
	return zones[DefaultZone]
}

// Now: waktu sekarang menurut zona desa pada context.
func Now(ctx context.Context) time.Time { return Clock().In(Location(ctx)) }

// Today: tanggal hari ini (YYYY-MM-DD) menurut zona desa — satu-satunya sumber "tanggal hari ini" untuk
// tanggal peristiwa/lapor/nomor surat. Jangan memakai time.Now()/current_date UTC: peristiwa jam 00:00-07:00 WIB
// akan tercatat sehari lebih awal.
func Today(ctx context.Context) string { return Now(ctx).Format("2006-01-02") }
