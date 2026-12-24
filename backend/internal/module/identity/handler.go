package identity

import (
	"context"
	"net/http"
	"time"

	"github.com/erakependudukan/backend/internal/auth"
	"github.com/erakependudukan/backend/internal/httpx"
	"github.com/erakependudukan/backend/internal/tenant"
	"golang.org/x/crypto/bcrypt"
)

func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	if err := h.DB.Ping(ctx); err != nil {
		httpx.Err(w, r, 503, "db_down")
		return
	}
	httpx.JSON(w, 200, map[string]string{"status": "ok"})
}

type loginReq struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func (h *Handler) tokens(ctx context.Context, uid int64, gid, did int) (map[string]any, error) {
	acc, err := h.Auth.NewAccess(uid, gid, did)
	if err != nil {
		return nil, err
	}
	ref, err := h.Auth.NewRefresh(ctx, uid)
	if err != nil {
		return nil, err
	}
	return map[string]any{"access_token": acc, "refresh_token": ref, "expires_in": int(auth.AccessTTL.Seconds())}, nil
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var in loginReq
	if httpx.Decode(r, &in) != nil || in.Username == "" {
		httpx.Err(w, r, 400, "bad_request")
		return
	}
	ctx := r.Context()
	key := in.Username + "|" + r.RemoteAddr
	if !h.Auth.LoginAllowed(ctx, key) {
		httpx.Err(w, r, 429, "too_many_attempts")
		return
	}
	var (
		id     int64
		gid    int
		did    *int
		hash   string
		dAktif *bool
	)
	err := h.DB.QueryRow(ctx, `SELECT u.id, u.grup_id, u.desa_id, u.password_hash, d.aktif
		FROM users u LEFT JOIN desa d ON d.id=u.desa_id WHERE u.username=$1 AND u.aktif`, in.Username).Scan(&id, &gid, &did, &hash, &dAktif)
	if err != nil || bcrypt.CompareHashAndPassword([]byte(hash), []byte(in.Password)) != nil {
		h.Auth.LoginFailed(ctx, key)
		httpx.Err(w, r, 401, "bad_credentials")
		return
	}
	if dAktif != nil && !*dAktif {
		httpx.Err(w, r, 403, "desa_inactive")
		return
	}
	h.Auth.LoginOK(ctx, key)
	h.DB.Exec(ctx, "UPDATE users SET last_login=now() WHERE id=$1", id)
	t, err := h.tokens(ctx, id, gid, derefInt(did))
	if err != nil {
		httpx.Err(w, r, 500, "token_failed")
		return
	}
	httpx.JSON(w, 200, t)
}

func derefInt(p *int) int {
	if p == nil {
		return 0
	}
	return *p
}

func (h *Handler) Refresh(w http.ResponseWriter, r *http.Request) {
	var in struct {
		RefreshToken string `json:"refresh_token"`
	}
	if httpx.Decode(r, &in) != nil {
		httpx.Err(w, r, 400, "bad_request")
		return
	}
	uid, err := h.Auth.ConsumeRefresh(r.Context(), in.RefreshToken)
	if err != nil {
		httpx.Err(w, r, 401, "invalid_refresh")
		return
	}
	var gid int
	var did *int
	if err := h.DB.QueryRow(r.Context(), "SELECT grup_id, desa_id FROM users WHERE id=$1 AND aktif", uid).Scan(&gid, &did); err != nil {
		httpx.Err(w, r, 401, "user_inactive")
		return
	}
	t, err := h.tokens(r.Context(), uid, gid, derefInt(did))
	if err != nil {
		httpx.Err(w, r, 500, "token_failed")
		return
	}
	httpx.JSON(w, 200, t)
}

func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	var in struct {
		RefreshToken string `json:"refresh_token"`
	}
	httpx.Decode(r, &in)
	h.Auth.RevokeRefresh(r.Context(), in.RefreshToken)
	w.WriteHeader(http.StatusNoContent)
}

// Me mengembalikan profil + menu sidebar sesuai hak akses grup.
func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	c := auth.From(r.Context())
	var nama, username string
	if err := h.DB.QueryRow(r.Context(), "SELECT nama, username FROM users WHERE id=$1", c.UserID).Scan(&nama, &username); err != nil {
		httpx.Err(w, r, 404, "not_found")
		return
	}
	rows, err := h.DB.Query(r.Context(), `SELECT m.slug, m.nama, m.url, coalesce(m.ikon,''), ga.level
		FROM modul m JOIN grup_akses ga ON ga.modul_id=m.id AND ga.grup_id=$1
		WHERE m.aktif AND ga.level>0 ORDER BY m.urut`, c.GrupID)
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	defer rows.Close()
	menu := []map[string]any{}
	for rows.Next() {
		var slug, nm, url, ikon string
		var lvl int
		rows.Scan(&slug, &nm, &url, &ikon, &lvl)
		menu = append(menu, map[string]any{"slug": slug, "nama": nm, "url": url, "ikon": ikon, "level": lvl})
	}
	isSuper := c.DesaID == 0
	me := map[string]any{"id": c.UserID, "username": username, "nama": nama, "menu": menu, "is_super": isSuper, "desa": nil}
	if id := tenant.From(r.Context()); id > 0 {
		var nm string
		if h.DB.QueryRow(r.Context(), "SELECT nama_desa FROM desa WHERE id=$1", id).Scan(&nm) == nil {
			me["desa"] = map[string]any{"id": id, "nama": nm}
		}
	}
	if isSuper { // admin platform: daftar desa aktif untuk dipilih
		ds := []map[string]any{}
		if drows, err := h.DB.Query(r.Context(), "SELECT id, nama_desa FROM desa WHERE aktif ORDER BY nama_desa"); err == nil {
			defer drows.Close()
			for drows.Next() {
				var did int
				var nm string
				drows.Scan(&did, &nm)
				ds = append(ds, map[string]any{"id": did, "nama": nm})
			}
		}
		me["desas"] = ds
	}
	httpx.JSON(w, 200, me)
}

// ChangePassword: pengguna mengganti password sendiri (wajib password lama). Semua sesi dicabut, login ulang diperlukan.
func (h *Handler) ChangePassword(w http.ResponseWriter, r *http.Request) {
	var in struct {
		OldPassword string `json:"old_password"`
		NewPassword string `json:"new_password"`
	}
	if httpx.Decode(r, &in) != nil {
		httpx.Err(w, r, 400, "bad_request")
		return
	}
	if len(in.NewPassword) < 8 || len(in.NewPassword) > 72 {
		httpx.Err(w, r, 422, "password_invalid")
		return
	}
	uid := auth.From(r.Context()).UserID
	var hash string
	if err := h.DB.QueryRow(r.Context(), "SELECT password_hash FROM users WHERE id=$1 AND aktif", uid).Scan(&hash); err != nil {
		httpx.Err(w, r, 404, "not_found")
		return
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(in.OldPassword)) != nil {
		httpx.Err(w, r, 403, "password_wrong")
		return
	}
	nh, err := bcrypt.GenerateFromPassword([]byte(in.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	if _, err := h.DB.Exec(r.Context(), "UPDATE users SET password_hash=$1 WHERE id=$2", string(nh), uid); err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	h.Auth.RevokeSessions(r.Context(), uid)
	w.WriteHeader(http.StatusNoContent)
}
