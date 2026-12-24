// Package tenant membawa ID desa (tenant) aktif melalui context.
// Lapisan pool database membaca nilai ini untuk mengisi `app.desa_id` yang dipakai kebijakan RLS.
package tenant

import "context"

type key struct{}

// With mengembalikan context berisi desa aktif (id <= 0 = belum dipilih).
func With(ctx context.Context, id int) context.Context { return context.WithValue(ctx, key{}, id) }

// From membaca desa aktif; 0 bila belum dipilih.
func From(ctx context.Context) int {
	id, _ := ctx.Value(key{}).(int)
	return id
}
