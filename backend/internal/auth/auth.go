package auth

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/erakependudukan/backend/internal/httpx"
	"github.com/golang-jwt/jwt/v5"
	"github.com/redis/go-redis/v9"
)

const (
	AccessTTL  = 15 * time.Minute
	RefreshTTL = 7 * 24 * time.Hour
)

// Presisi milidetik pada iat/exp agar pencabutan sesi akurat (default pustaka: detik).
func init() { jwt.TimePrecision = time.Millisecond }

type Claims struct {
	UserID int64 `json:"uid"`
	GrupID int   `json:"gid"`
	DesaID int   `json:"did"` // 0 = admin platform (memilih desa lewat header X-Desa-ID)
	jwt.RegisteredClaims
}

type Service struct {
	secret []byte
	rdb    *redis.Client
}

func New(secret string, rdb *redis.Client) *Service {
	return &Service{secret: []byte(secret), rdb: rdb}
}

func (s *Service) NewAccess(uid int64, gid, did int) (string, error) {
	c := Claims{UserID: uid, GrupID: gid, DesaID: did, RegisteredClaims: jwt.RegisteredClaims{
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(AccessTTL)),
		IssuedAt:  jwt.NewNumericDate(time.Now()),
	}}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, c).SignedString(s.secret)
}

func (s *Service) Parse(tok string) (*Claims, error) {
	c := &Claims{}
	t, err := jwt.ParseWithClaims(tok, c, func(*jwt.Token) (any, error) { return s.secret, nil }, jwt.WithValidMethods([]string{"HS256"}))
	if err != nil || !t.Valid {
		return nil, errors.New("token tidak valid")
	}
	return c, nil
}

// NewRefresh menyimpan refresh token opaque di Redis (bisa dicabut).
func (s *Service) NewRefresh(ctx context.Context, uid int64) (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	tok := hex.EncodeToString(b)
	pipe := s.rdb.TxPipeline()
	pipe.Set(ctx, "refresh:"+tok, uid, RefreshTTL)
	pipe.SAdd(ctx, userRefreshKey(uid), tok) // indeks per pengguna agar semua sesi bisa dicabut
	pipe.Expire(ctx, userRefreshKey(uid), RefreshTTL)
	_, err := pipe.Exec(ctx)
	return tok, err
}

func userRefreshKey(uid int64) string { return "userrefresh:" + strconv.FormatInt(uid, 10) }
func revokedKey(uid int64) string     { return "revokedat:" + strconv.FormatInt(uid, 10) }

// ConsumeRefresh memvalidasi + menghapus (rotasi) refresh token.
func (s *Service) ConsumeRefresh(ctx context.Context, tok string) (int64, error) {
	v, err := s.rdb.GetDel(ctx, "refresh:"+tok).Result()
	if err != nil {
		return 0, errors.New("refresh token tidak valid")
	}
	uid, err := strconv.ParseInt(v, 10, 64)
	if err == nil {
		s.rdb.SRem(ctx, userRefreshKey(uid), tok)
	}
	return uid, err
}

// InvalidateAccess membuat semua access token pengguna yang terbit sebelum sekarang ditolak (refresh token tetap sah,
// jadi klien otomatis memperoleh token baru dengan klaim terkini). Dipakai saat grup pengguna berubah.
func (s *Service) InvalidateAccess(ctx context.Context, uid int64) {
	s.rdb.Set(ctx, revokedKey(uid), time.Now().UnixMilli(), AccessTTL+time.Minute)
}

// RevokeSessions mencabut seluruh sesi pengguna: access token lama ditolak dan semua refresh token dihapus.
// Dipakai saat pengguna dinonaktifkan atau password direset.
func (s *Service) RevokeSessions(ctx context.Context, uid int64) {
	s.InvalidateAccess(ctx, uid)
	toks, _ := s.rdb.SMembers(ctx, userRefreshKey(uid)).Result()
	keys := make([]string, 0, len(toks)+1)
	for _, t := range toks {
		keys = append(keys, "refresh:"+t)
	}
	keys = append(keys, userRefreshKey(uid))
	s.rdb.Del(ctx, keys...)
}

func (s *Service) RevokeRefresh(ctx context.Context, tok string) { s.rdb.Del(ctx, "refresh:"+tok) }

// LoginAllowed: rate-limit sederhana 5 percobaan gagal / 15 menit per username+IP.
func (s *Service) LoginAllowed(ctx context.Context, key string) bool {
	n, _ := s.rdb.Get(ctx, "loginfail:"+key).Int()
	return n < 5
}
func (s *Service) LoginFailed(ctx context.Context, key string) {
	k := "loginfail:" + key
	if s.rdb.Incr(ctx, k).Val() == 1 {
		s.rdb.Expire(ctx, k, 15*time.Minute)
	}
}
func (s *Service) LoginOK(ctx context.Context, key string) { s.rdb.Del(ctx, "loginfail:"+key) }

type ctxKey struct{}

// Middleware mewajibkan header Authorization: Bearer <jwt>.
func (s *Service) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := r.Header.Get("Authorization")
		if !strings.HasPrefix(h, "Bearer ") {
			httpx.Err(w, r, http.StatusUnauthorized, "unauthorized")
			return
		}
		c, err := s.Parse(strings.TrimPrefix(h, "Bearer "))
		if err != nil {
			httpx.Err(w, r, http.StatusUnauthorized, "unauthorized")
			return
		}
		if at, err := s.rdb.Get(r.Context(), revokedKey(c.UserID)).Int64(); err == nil && c.IssuedAt != nil && c.IssuedAt.UnixMilli() <= at {
			httpx.Err(w, r, http.StatusUnauthorized, "unauthorized")
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), ctxKey{}, c)))
	})
}

func From(ctx context.Context) *Claims { c, _ := ctx.Value(ctxKey{}).(*Claims); return c }
