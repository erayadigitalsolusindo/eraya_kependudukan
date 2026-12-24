package pengguna

import (
	"context"
	"errors"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/erakependudukan/backend/internal/app"
	"github.com/erakependudukan/backend/internal/auth"
	"github.com/erakependudukan/backend/internal/httpx"
	"github.com/erakependudukan/backend/internal/tenant"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"golang.org/x/crypto/bcrypt"
)

var (
	reUsername = regexp.MustCompile(`^[a-z0-9._-]{3,50}$`)
	reEmail    = regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`)
)

const maxLevel = 3

// levels membaca hak akses (slug -> level) sebuah grup.
func levels(ctx context.Context, q interface {
	Query(context.Context, string, ...any) (pgx.Rows, error)
}, grupID int) (map[string]int, error) {
	rows, err := q.Query(ctx, `SELECT m.slug, ga.level FROM grup_akses ga JOIN modul m ON m.id=ga.modul_id WHERE ga.grup_id=$1 AND ga.level>0`, grupID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]int{}
	for rows.Next() {
		var s string
		var l int
		if err := rows.Scan(&s, &l); err != nil {
			return nil, err
		}
		out[s] = l
	}
	return out, rows.Err()
}

// within: setiap hak pada target tidak boleh melebihi hak pelaku (mencegah eskalasi hak).
func within(target, actor map[string]int) bool {
	for slug, l := range target {
		if l > actor[slug] {
			return false
		}
	}
	return true
}

// assignable memuat grup yang boleh dipakai pengguna desa ini (bawaan sistem non-platform atau milik desa).
func assignable(ctx context.Context, tx pgx.Tx, grupID, desa int) bool {
	var one int
	return tx.QueryRow(ctx, `SELECT 1 FROM grup WHERE id=$1 AND NOT platform AND (desa_id IS NULL OR desa_id=$2)`, grupID, desa).Scan(&one) == nil
}

// adminCount: jumlah pengguna aktif di desa dengan hak penuh (level 3) atas modul pengguna.
func adminCount(ctx context.Context, tx pgx.Tx, desa int) (int, error) {
	var n int
	err := tx.QueryRow(ctx, `SELECT count(*) FROM users u JOIN grup_akses ga ON ga.grup_id=u.grup_id AND ga.level=3
		JOIN modul m ON m.id=ga.modul_id AND m.slug=$2 WHERE u.desa_id=$1 AND u.aktif`, desa, slug).Scan(&n)
	return n, err
}

func isCheckViolation(err error) bool {
	var pe *pgconn.PgError
	return errors.As(err, &pe) && pe.Code == "23514"
}

// ---------------------------------------------------------------- pengguna

func (h *Handler) ListUsers(w http.ResponseWriter, r *http.Request) {
	desa := tenant.From(r.Context())
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	if page < 1 {
		page = 1
	}
	const size = 20
	cari := "%" + r.URL.Query().Get("cari") + "%"
	var total int
	h.DB.QueryRow(r.Context(), "SELECT count(*) FROM users WHERE desa_id=$1 AND (username ILIKE $2 OR nama ILIKE $2)", desa, cari).Scan(&total)
	rows, err := h.DB.Query(r.Context(), `SELECT u.id, u.username, u.nama, coalesce(u.email,''), u.grup_id, g.nama, u.aktif, u.last_login
		FROM users u JOIN grup g ON g.id=u.grup_id WHERE u.desa_id=$1 AND (u.username ILIKE $2 OR u.nama ILIKE $2)
		ORDER BY u.nama, u.id LIMIT $3 OFFSET $4`, desa, cari, size, (page-1)*size)
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	defer rows.Close()
	data := []map[string]any{}
	for rows.Next() {
		var id int64
		var gid int
		var username, nama, email, gnama string
		var aktif bool
		var last *time.Time
		if err := rows.Scan(&id, &username, &nama, &email, &gid, &gnama, &aktif, &last); err != nil {
			httpx.Err(w, r, 500, "internal_error")
			return
		}
		data = append(data, map[string]any{"id": id, "username": username, "nama": nama, "email": email, "grup_id": gid, "grup": gnama, "aktif": aktif, "last_login": last})
	}
	httpx.JSON(w, 200, map[string]any{"data": data, "total": total, "page": page, "size": size})
}

type userIn struct {
	Username string `json:"username"`
	Nama     string `json:"nama"`
	Email    string `json:"email"`
	Password string `json:"password"`
	GrupID   int    `json:"grup_id"`
	Aktif    *bool  `json:"aktif"`
}

func validPassword(p string) bool { return len(p) >= 8 && len(p) <= 72 }

func (h *Handler) CreateUser(w http.ResponseWriter, r *http.Request) {
	var in userIn
	if httpx.Decode(r, &in) != nil {
		httpx.Err(w, r, 400, "bad_request")
		return
	}
	in.Username, in.Nama, in.Email = strings.ToLower(strings.TrimSpace(in.Username)), strings.TrimSpace(in.Nama), strings.TrimSpace(in.Email)
	if !reUsername.MatchString(in.Username) || in.Nama == "" || len(in.Nama) > 50 || in.GrupID == 0 || (in.Email != "" && (len(in.Email) > 100 || !reEmail.MatchString(in.Email))) {
		httpx.Err(w, r, 422, "user_input_invalid")
		return
	}
	if !validPassword(in.Password) {
		httpx.Err(w, r, 422, "password_invalid")
		return
	}
	desa := tenant.From(r.Context())
	actor := auth.From(r.Context())
	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	tx, err := h.DB.Begin(r.Context())
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	defer tx.Rollback(r.Context())
	if !assignable(r.Context(), tx, in.GrupID, desa) {
		httpx.Err(w, r, 422, "group_not_allowed")
		return
	}
	mine, err := levels(r.Context(), tx, actor.GrupID)
	target, err2 := levels(r.Context(), tx, in.GrupID)
	if err != nil || err2 != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	if !within(target, mine) {
		httpx.Err(w, r, 403, "level_exceeds")
		return
	}
	var id int64
	err = tx.QueryRow(r.Context(), `INSERT INTO users(username,password_hash,nama,email,grup_id,desa_id) VALUES($1,$2,$3,nullif($4,''),$5,$6) RETURNING id`,
		in.Username, string(hash), in.Nama, in.Email, in.GrupID, desa).Scan(&id)
	switch {
	case app.UniqueName(err) == "users_email_key":
		httpx.Err(w, r, 409, "email_taken")
		return
	case app.UniqueName(err) != "":
		httpx.Err(w, r, 409, "username_taken")
		return
	case isCheckViolation(err):
		httpx.Err(w, r, 422, "group_not_allowed")
		return
	case err != nil:
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	if err = tx.Commit(r.Context()); err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	httpx.JSON(w, 201, map[string]any{"id": id})
}

func (h *Handler) UpdateUser(w http.ResponseWriter, r *http.Request) {
	id, ok := app.IDParam(r, "id")
	var in userIn
	if !ok || httpx.Decode(r, &in) != nil {
		httpx.Err(w, r, 400, "bad_request")
		return
	}
	in.Nama, in.Email = strings.TrimSpace(in.Nama), strings.TrimSpace(in.Email)
	if in.Nama == "" || len(in.Nama) > 50 || in.GrupID == 0 || in.Aktif == nil || (in.Email != "" && (len(in.Email) > 100 || !reEmail.MatchString(in.Email))) {
		httpx.Err(w, r, 422, "user_input_invalid")
		return
	}
	desa := tenant.From(r.Context())
	actor := auth.From(r.Context())
	tx, err := h.DB.Begin(r.Context())
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	defer tx.Rollback(r.Context())

	var curGrup int
	var curAktif bool
	if err = tx.QueryRow(r.Context(), "SELECT grup_id, aktif FROM users WHERE id=$1 AND desa_id=$2 FOR UPDATE", id, desa).Scan(&curGrup, &curAktif); err != nil {
		httpx.Err(w, r, 404, "user_not_found")
		return
	}
	self := id == actor.UserID
	if self && (!*in.Aktif || in.GrupID != curGrup) {
		httpx.Err(w, r, 409, "self_lockout")
		return
	}
	mine, err := levels(r.Context(), tx, actor.GrupID)
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	curLv, _ := levels(r.Context(), tx, curGrup)
	if !within(curLv, mine) { // tidak boleh mengubah pengguna yang haknya lebih tinggi
		httpx.Err(w, r, 403, "level_exceeds")
		return
	}
	if in.GrupID != curGrup {
		if !assignable(r.Context(), tx, in.GrupID, desa) {
			httpx.Err(w, r, 422, "group_not_allowed")
			return
		}
		newLv, _ := levels(r.Context(), tx, in.GrupID)
		if !within(newLv, mine) {
			httpx.Err(w, r, 403, "level_exceeds")
			return
		}
	}
	_, err = tx.Exec(r.Context(), "UPDATE users SET nama=$1, email=nullif($2,''), grup_id=$3, aktif=$4 WHERE id=$5 AND desa_id=$6", in.Nama, in.Email, in.GrupID, *in.Aktif, id, desa)
	switch {
	case app.UniqueName(err) != "":
		httpx.Err(w, r, 409, "email_taken")
		return
	case isCheckViolation(err):
		httpx.Err(w, r, 422, "group_not_allowed")
		return
	case err != nil:
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	if n, err := adminCount(r.Context(), tx, desa); err != nil || n == 0 {
		if err != nil {
			httpx.Err(w, r, 500, "internal_error")
			return
		}
		httpx.Err(w, r, 409, "last_admin")
		return
	}
	if err = tx.Commit(r.Context()); err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	switch {
	case curAktif && !*in.Aktif:
		h.Auth.RevokeSessions(r.Context(), id)
	case in.GrupID != curGrup:
		h.Auth.InvalidateAccess(r.Context(), id) // token membawa grup lama; refresh menerbitkan yang baru
	}
	w.WriteHeader(http.StatusNoContent)
}

// ResetPassword: admin menetapkan password baru; seluruh sesi pengguna dicabut.
func (h *Handler) ResetPassword(w http.ResponseWriter, r *http.Request) {
	id, ok := app.IDParam(r, "id")
	var in userIn
	if !ok || httpx.Decode(r, &in) != nil {
		httpx.Err(w, r, 400, "bad_request")
		return
	}
	if !validPassword(in.Password) {
		httpx.Err(w, r, 422, "password_invalid")
		return
	}
	desa := tenant.From(r.Context())
	actor := auth.From(r.Context())
	var tgrup int
	if err := h.DB.QueryRow(r.Context(), "SELECT grup_id FROM users WHERE id=$1 AND desa_id=$2", id, desa).Scan(&tgrup); err != nil {
		httpx.Err(w, r, 404, "user_not_found")
		return
	}
	mine, err1 := levelsPool(r.Context(), h, actor.GrupID)
	target, err2 := levelsPool(r.Context(), h, tgrup)
	if err1 != nil || err2 != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	if !within(target, mine) {
		httpx.Err(w, r, 403, "level_exceeds")
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	if _, err := h.DB.Exec(r.Context(), "UPDATE users SET password_hash=$1 WHERE id=$2 AND desa_id=$3", string(hash), id, desa); err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	h.Auth.RevokeSessions(r.Context(), id)
	w.WriteHeader(http.StatusNoContent)
}

func levelsPool(ctx context.Context, h *Handler, grupID int) (map[string]int, error) {
	return levels(ctx, h.DB, grupID)
}

// ---------------------------------------------------------------- modul & grup

func (h *Handler) ListModul(w http.ResponseWriter, r *http.Request) {
	rows, err := h.DB.Query(r.Context(), "SELECT id, slug, nama, coalesce(ikon,'') FROM modul WHERE aktif AND NOT platform ORDER BY urut")
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var id int
		var slug, nama, ikon string
		rows.Scan(&id, &slug, &nama, &ikon)
		out = append(out, map[string]any{"id": id, "slug": slug, "nama": nama, "ikon": ikon})
	}
	httpx.JSON(w, 200, out)
}

func (h *Handler) ListGrup(w http.ResponseWriter, r *http.Request) {
	desa := tenant.From(r.Context())
	rows, err := h.DB.Query(r.Context(), `SELECT g.id, g.nama, g.desa_id IS NULL,
		(SELECT count(*) FROM users u WHERE u.grup_id=g.id AND u.desa_id=$1)
		FROM grup g WHERE NOT g.platform AND (g.desa_id IS NULL OR g.desa_id=$1) ORDER BY (g.desa_id IS NULL) DESC, g.nama`, desa)
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	type grp struct {
		ID     int            `json:"id"`
		Nama   string         `json:"nama"`
		Sistem bool           `json:"sistem"`
		Users  int            `json:"jumlah_pengguna"`
		Akses  map[string]int `json:"akses"`
	}
	list := []*grp{}
	byID := map[int]*grp{}
	ids := []int{}
	for rows.Next() {
		g := &grp{Akses: map[string]int{}}
		if err := rows.Scan(&g.ID, &g.Nama, &g.Sistem, &g.Users); err != nil {
			rows.Close()
			httpx.Err(w, r, 500, "internal_error")
			return
		}
		list, byID[g.ID] = append(list, g), g
		ids = append(ids, g.ID)
	}
	rows.Close()
	ar, err := h.DB.Query(r.Context(), `SELECT ga.grup_id, m.slug, ga.level FROM grup_akses ga JOIN modul m ON m.id=ga.modul_id
		WHERE ga.level>0 AND NOT m.platform AND ga.grup_id = ANY($1)`, ids)
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	defer ar.Close()
	for ar.Next() {
		var gid, lvl int
		var s string
		ar.Scan(&gid, &s, &lvl)
		if g := byID[gid]; g != nil {
			g.Akses[s] = lvl
		}
	}
	httpx.JSON(w, 200, list)
}

type grupIn struct {
	Nama  string         `json:"nama"`
	Akses map[string]int `json:"akses"`
}

// validateAkses memeriksa slug (modul non-platform), rentang level, dan batas hak pelaku.
func (h *Handler) validateAkses(ctx context.Context, tx pgx.Tx, in grupIn, actorGrup int) (map[int]int, string) {
	slugs := make([]string, 0, len(in.Akses))
	for s, l := range in.Akses {
		if l < 0 || l > maxLevel {
			return nil, "group_input_invalid"
		}
		slugs = append(slugs, s)
	}
	ids := map[string]int{}
	if len(slugs) > 0 {
		rows, err := tx.Query(ctx, "SELECT slug, id FROM modul WHERE aktif AND NOT platform AND slug = ANY($1)", slugs)
		if err != nil {
			return nil, "internal_error"
		}
		for rows.Next() {
			var s string
			var id int
			rows.Scan(&s, &id)
			ids[s] = id
		}
		rows.Close()
	}
	mine, err := levels(ctx, tx, actorGrup)
	if err != nil {
		return nil, "internal_error"
	}
	out := map[int]int{}
	for s, l := range in.Akses {
		id, ok := ids[s]
		if !ok {
			return nil, "group_input_invalid"
		}
		if l > mine[s] {
			return nil, "level_exceeds"
		}
		if l > 0 {
			out[id] = l
		}
	}
	return out, ""
}

func (h *Handler) saveAkses(ctx context.Context, tx pgx.Tx, grupID int, akses map[int]int) error {
	if _, err := tx.Exec(ctx, "DELETE FROM grup_akses WHERE grup_id=$1", grupID); err != nil {
		return err
	}
	for mid, l := range akses {
		if _, err := tx.Exec(ctx, "INSERT INTO grup_akses(grup_id,modul_id,level) VALUES($1,$2,$3)", grupID, mid, l); err != nil {
			return err
		}
	}
	return nil
}

func (h *Handler) CreateGrup(w http.ResponseWriter, r *http.Request) {
	var in grupIn
	if httpx.Decode(r, &in) != nil {
		httpx.Err(w, r, 400, "bad_request")
		return
	}
	in.Nama = strings.TrimSpace(in.Nama)
	if in.Nama == "" || len(in.Nama) > 50 {
		httpx.Err(w, r, 422, "group_input_invalid")
		return
	}
	desa := tenant.From(r.Context())
	tx, err := h.DB.Begin(r.Context())
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	defer tx.Rollback(r.Context())
	akses, code := h.validateAkses(r.Context(), tx, in, auth.From(r.Context()).GrupID)
	if code != "" {
		httpx.Err(w, r, codeStatus(code), code)
		return
	}
	var id int
	err = tx.QueryRow(r.Context(), "INSERT INTO grup(nama,desa_id) VALUES($1,$2) RETURNING id", in.Nama, desa).Scan(&id)
	if app.UniqueName(err) != "" {
		httpx.Err(w, r, 409, "group_name_taken")
		return
	}
	if err != nil || h.saveAkses(r.Context(), tx, id, akses) != nil || tx.Commit(r.Context()) != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	httpx.JSON(w, 201, map[string]any{"id": id})
}

// ownGrup memuat grup khusus desa ini; sistem=true bila grup bawaan (hanya-baca).
func ownGrup(ctx context.Context, tx pgx.Tx, id int64, desa int) (found, system bool) {
	var d *int
	var platform bool
	if tx.QueryRow(ctx, "SELECT desa_id, platform FROM grup WHERE id=$1", id).Scan(&d, &platform) != nil || platform {
		return false, false
	}
	if d == nil {
		return true, true
	}
	return *d == desa, false
}

func (h *Handler) UpdateGrup(w http.ResponseWriter, r *http.Request) {
	id, ok := app.IDParam(r, "id")
	var in grupIn
	if !ok || httpx.Decode(r, &in) != nil || strings.TrimSpace(in.Nama) == "" || len(in.Nama) > 50 {
		httpx.Err(w, r, 422, "group_input_invalid")
		return
	}
	desa := tenant.From(r.Context())
	tx, err := h.DB.Begin(r.Context())
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	defer tx.Rollback(r.Context())
	found, system := ownGrup(r.Context(), tx, id, desa)
	if !found {
		httpx.Err(w, r, 404, "group_not_found")
		return
	}
	if system {
		httpx.Err(w, r, 403, "group_system_readonly")
		return
	}
	akses, code := h.validateAkses(r.Context(), tx, in, auth.From(r.Context()).GrupID)
	if code != "" {
		httpx.Err(w, r, codeStatus(code), code)
		return
	}
	_, err = tx.Exec(r.Context(), "UPDATE grup SET nama=$1 WHERE id=$2 AND desa_id=$3", strings.TrimSpace(in.Nama), id, desa)
	if app.UniqueName(err) != "" {
		httpx.Err(w, r, 409, "group_name_taken")
		return
	}
	if err != nil || h.saveAkses(r.Context(), tx, int(id), akses) != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	if n, err := adminCount(r.Context(), tx, desa); err != nil || n == 0 { // perubahan hak tidak boleh menghilangkan administrator terakhir
		if err != nil {
			httpx.Err(w, r, 500, "internal_error")
			return
		}
		httpx.Err(w, r, 409, "last_admin")
		return
	}
	if err = tx.Commit(r.Context()); err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) DeleteGrup(w http.ResponseWriter, r *http.Request) {
	id, ok := app.IDParam(r, "id")
	if !ok {
		httpx.Err(w, r, 400, "invalid_id")
		return
	}
	desa := tenant.From(r.Context())
	tx, err := h.DB.Begin(r.Context())
	if err != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	defer tx.Rollback(r.Context())
	found, system := ownGrup(r.Context(), tx, id, desa)
	if !found {
		httpx.Err(w, r, 404, "group_not_found")
		return
	}
	if system {
		httpx.Err(w, r, 403, "group_system_readonly")
		return
	}
	var n int
	tx.QueryRow(r.Context(), "SELECT count(*) FROM users WHERE grup_id=$1", id).Scan(&n)
	if n > 0 {
		httpx.Err(w, r, 409, "group_in_use")
		return
	}
	if _, err = tx.Exec(r.Context(), "DELETE FROM grup WHERE id=$1 AND desa_id=$2", id, desa); err != nil || tx.Commit(r.Context()) != nil {
		httpx.Err(w, r, 500, "internal_error")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// codeStatus memetakan kode galat validasi hak akses ke status HTTP.
func codeStatus(code string) int {
	switch code {
	case "level_exceeds":
		return 403
	case "group_input_invalid":
		return 422
	}
	return 500
}
