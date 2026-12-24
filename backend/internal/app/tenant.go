package app

import (
	"net/http"
	"strconv"

	"github.com/erakependudukan/backend/internal/auth"
	"github.com/erakependudukan/backend/internal/httpx"
	"github.com/erakependudukan/backend/internal/tenant"
)

// Tenant menentukan desa untuk request (dipasang setelah Auth.Middleware):
//   - pengguna desa  : desa dari token (header X-Desa-ID diabaikan -> tidak bisa pindah desa)
//   - admin platform : desa dari header X-Desa-ID (opsional; tanpa header = belum memilih desa)
//
// Desa harus ada dan aktif. Hasilnya dibawa lewat context ke lapisan DB (RLS).
func (d *Deps) Tenant(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c := auth.From(r.Context())
		id := c.DesaID
		if id == 0 {
			if h := r.Header.Get("X-Desa-ID"); h != "" {
				n, err := strconv.Atoi(h)
				if err != nil || n <= 0 {
					httpx.Err(w, r, http.StatusBadRequest, "invalid_desa")
					return
				}
				id = n
			}
		}
		var zona string
		if id > 0 {
			var aktif bool
			// tabel desa tidak ber-RLS; konteks tanpa tenant agar tidak tercampur
			if err := d.DB.QueryRow(tenant.With(r.Context(), 0), "SELECT aktif, zona_waktu FROM desa WHERE id=$1", id).Scan(&aktif, &zona); err != nil {
				httpx.Err(w, r, http.StatusNotFound, "desa_not_found")
				return
			}
			if !aktif {
				httpx.Err(w, r, http.StatusForbidden, "desa_inactive")
				return
			}
		}
		ctx := tenant.With(r.Context(), id)
		if zona != "" {
			ctx = tenant.WithZone(ctx, zona)
		}
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// RequireDesa menolak request data desa bila belum ada desa terpilih (admin platform tanpa X-Desa-ID).
func (d *Deps) RequireDesa(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if tenant.From(r.Context()) == 0 {
			httpx.Err(w, r, http.StatusBadRequest, "desa_required")
			return
		}
		next.ServeHTTP(w, r)
	})
}

// RequireSuper membatasi rute pada admin platform (pengguna tanpa desa).
func (d *Deps) RequireSuper(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if c := auth.From(r.Context()); c == nil || c.DesaID != 0 {
			httpx.Err(w, r, http.StatusForbidden, "forbidden")
			return
		}
		next.ServeHTTP(w, r)
	})
}
