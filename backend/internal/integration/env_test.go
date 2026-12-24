// Package integration berisi uji integrasi lintas modul terhadap PostgreSQL + Redis nyata.
//
// Satu database sementara dibuat per proses uji (migrasi penuh + role runtime non-superuser, jadi RLS aktif
// seperti produksi). Setiap tes mendapat desa & pengguna sendiri sehingga tes saling terisolasi lewat RLS.
// Bila Postgres/Redis dev tidak menyala, semua tes dilewati (go test tetap hijau).
//
// Koneksi mengikuti env aplikasi: MIGRATE_DATABASE_URL (pemilik skema), DATABASE_URL (role runtime), REDIS_URL.
package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"sync/atomic"
	"testing"
	"time"

	"github.com/erakependudukan/backend/internal/app"
	"github.com/erakependudukan/backend/internal/auth"
	"github.com/erakependudukan/backend/internal/config"
	"github.com/erakependudukan/backend/internal/crypt"
	"github.com/erakependudukan/backend/internal/module/audit"
	"github.com/erakependudukan/backend/internal/module/bantuan"
	"github.com/erakependudukan/backend/internal/module/desa"
	"github.com/erakependudukan/backend/internal/module/kas"
	"github.com/erakependudukan/backend/internal/module/keluarga"
	"github.com/erakependudukan/backend/internal/module/kualitas"
	"github.com/erakependudukan/backend/internal/module/laporan"
	"github.com/erakependudukan/backend/internal/module/master"
	"github.com/erakependudukan/backend/internal/module/mutasi"
	"github.com/erakependudukan/backend/internal/module/pekerjaan"
	"github.com/erakependudukan/backend/internal/module/silsilah"
	"github.com/erakependudukan/backend/internal/module/struktur"
	"github.com/erakependudukan/backend/internal/module/penduduk"
	"github.com/erakependudukan/backend/internal/module/surat"
	"github.com/erakependudukan/backend/internal/module/wilayah"
	"github.com/erakependudukan/backend/internal/platform"
	"github.com/erakependudukan/backend/internal/tenant"
	"github.com/erakependudukan/backend/migrations"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

// shared dibangun sekali di TestMain; nil bila lingkungan uji tidak tersedia.
var shared *sharedEnv

type sharedEnv struct {
	dbName string
	maint  *pgxpool.Pool // koneksi pemilik ke database "postgres" (buat/hapus DB uji)
	admin  *pgxpool.Pool // pemilik skema pada DB uji
	deps   *app.Deps
	router http.Handler
	rdb    *redis.Client
}

func withDB(raw, name string) string {
	u, err := url.Parse(raw)
	if err != nil {
		log.Fatalf("url db: %v", err)
	}
	u.Path = "/" + name
	return u.String()
}

func TestMain(m *testing.M) {
	shared = setup()
	code := m.Run()
	if shared != nil {
		shared.teardown()
	}
	os.Exit(code)
}

func setup() *sharedEnv {
	cfg := config.Load()
	crypt.Init("kunci-data-uji") // kunci enkripsi data sensitif (di aplikasi diinisialisasi di main)
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	skip := func(why string, err error) *sharedEnv {
		log.Printf("uji integrasi DILEWATI: %s: %v", why, err)
		return nil
	}

	migrateURL := cfg.MigrateURL
	if migrateURL == "" {
		migrateURL = cfg.DatabaseURL
	}
	maint, err := platform.NewPG(ctx, withDB(migrateURL, "postgres"))
	if err != nil {
		return skip("postgres", err)
	}
	ropt, err := redis.ParseURL(cfg.RedisURL)
	if err != nil {
		return skip("redis url", err)
	}
	ropt.DB = 9 // jangan campur dengan data dev (db 0)
	rdb := redis.NewClient(ropt)
	if err := rdb.Ping(ctx).Err(); err != nil {
		maint.Close()
		return skip("redis", err)
	}

	name := fmt.Sprintf("era_it_%d_%d", os.Getpid(), time.Now().Unix())
	if _, err := maint.Exec(ctx, "CREATE DATABASE "+name); err != nil {
		maint.Close()
		return skip("buat database uji", err)
	}
	s := &sharedEnv{dbName: name, maint: maint, rdb: rdb}
	fail := func(what string, err error) *sharedEnv {
		s.teardown()
		log.Fatalf("setup uji integrasi: %s: %v", what, err)
		return nil
	}

	s.admin, err = platform.NewPG(ctx, withDB(migrateURL, name))
	if err != nil {
		return fail("admin pool", err)
	}
	if err := platform.Migrate(ctx, s.admin, migrations.FS); err != nil {
		return fail("migrate", err)
	}
	appURL := withDB(cfg.DatabaseURL, name)
	if err := platform.EnsureAppRole(ctx, s.admin, appURL); err != nil {
		return fail("role aplikasi", err)
	}
	db, err := platform.NewTenantPG(ctx, appURL)
	if err != nil {
		return fail("pool runtime", err)
	}
	if err := platform.EnsurePartitions(ctx, db); err != nil {
		return fail("partisi", err)
	}

	s.deps = &app.Deps{DB: db, Auth: auth.New("rahasia-uji", rdb)} // Cache nil = tanpa cache
	if err := master.Load(ctx, db); err != nil {
		log.Fatalf("master data: %v", err)
	}
	modules := []app.Module{
		wilayah.New(s.deps), penduduk.New(s.deps), keluarga.New(s.deps), mutasi.New(s.deps),
		audit.New(s.deps), kualitas.New(s.deps), laporan.New(s.deps), desa.New(s.deps), kas.New(s.deps), surat.New(s.deps), pekerjaan.New(s.deps), master.New(s.deps), silsilah.New(s.deps), struktur.New(s.deps), bantuan.New(s.deps),
	}
	r := chi.NewRouter()
	r.Route("/api/v1", func(r chi.Router) {
		r.Use(s.deps.Auth.Middleware, s.deps.Tenant)
		for _, mod := range modules {
			mod.Register(r)
		}
	})
	s.router = r
	return s
}

func (s *sharedEnv) teardown() {
	if s.deps != nil {
		s.deps.DB.Close()
	}
	if s.admin != nil {
		s.admin.Close()
	}
	if s.rdb != nil {
		s.rdb.Close()
	}
	if s.maint != nil {
		s.maint.Exec(context.Background(), "DROP DATABASE IF EXISTS "+s.dbName+" WITH (FORCE)")
		s.maint.Close()
	}
}

// ---------------------------------------------------------------- Env per tes

var seq atomic.Int64

// Env = satu desa + satu pengguna (grup tertentu) untuk satu tes.
type Env struct {
	t      *testing.T
	DesaID int
	UserID int64
	token  string
	RT     int // id wilayah RT bawaan
}

// newEnv membuat desa baru dan administrator desa (grup bawaan "Administrator").
func newEnv(t *testing.T) *Env { return newEnvGrup(t, "Administrator", true) }

func newEnvGrup(t *testing.T, grup string, withRT bool) *Env {
	t.Helper()
	if shared == nil {
		t.Skip("Postgres/Redis tidak tersedia")
	}
	ctx := context.Background()
	n := seq.Add(1)
	e := &Env{t: t}
	if err := shared.admin.QueryRow(ctx, "INSERT INTO desa(nama_desa, kode_desa) VALUES($1,$2) RETURNING id",
		fmt.Sprintf("Desa Uji %d", n), fmt.Sprintf("uji-%d-%d", os.Getpid(), n)).Scan(&e.DesaID); err != nil {
		t.Fatal(err)
	}
	var gid int
	if err := shared.admin.QueryRow(ctx, "SELECT id FROM grup WHERE nama=$1 AND desa_id IS NULL", grup).Scan(&gid); err != nil {
		t.Fatal(err)
	}
	if err := shared.admin.QueryRow(ctx, "INSERT INTO users(username,password_hash,nama,grup_id,desa_id) VALUES($1,'x','Penguji',$2,$3) RETURNING id",
		fmt.Sprintf("uji%d_%d", os.Getpid(), n), gid, e.DesaID).Scan(&e.UserID); err != nil {
		t.Fatal(err)
	}
	tok, err := shared.deps.Auth.NewAccess(e.UserID, gid, e.DesaID)
	if err != nil {
		t.Fatal(err)
	}
	e.token = tok
	if withRT {
		e.RT = e.wilayahRT("01", "01")
	}
	return e
}

// ctx membawa desa env ini (RLS) untuk akses DB langsung.
func (e *Env) ctx() context.Context { return tenant.With(context.Background(), e.DesaID) }

// Resp hasil satu panggilan HTTP.
type Resp struct {
	Code int
	Body []byte
	t    *testing.T
}

func (r Resp) JSON(v any) {
	r.t.Helper()
	if err := json.Unmarshal(r.Body, v); err != nil {
		r.t.Fatalf("JSON tidak valid: %v\n%s", err, r.Body)
	}
}

func (r Resp) ID() int64 {
	r.t.Helper()
	var o struct {
		ID int64 `json:"id"`
	}
	r.JSON(&o)
	return o.ID
}

// do memanggil API sebagai pengguna env ini.
func (e *Env) do(method, path string, body any) Resp {
	e.t.Helper()
	var rd *bytes.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			e.t.Fatal(err)
		}
		rd = bytes.NewReader(b)
	} else {
		rd = bytes.NewReader(nil)
	}
	req := httptest.NewRequest(method, "/api/v1"+path, rd)
	req.Header.Set("Authorization", "Bearer "+e.token)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	shared.router.ServeHTTP(w, req)
	return Resp{Code: w.Code, Body: w.Body.Bytes(), t: e.t}
}

// ok memastikan kode status yang diharapkan.
func (e *Env) ok(method, path string, body any, want int) Resp {
	e.t.Helper()
	r := e.do(method, path, body)
	if r.Code != want {
		e.t.Fatalf("%s %s: kode %d, harapan %d\n%s", method, path, r.Code, want, r.Body)
	}
	return r
}

// wilayahRT membuat dusun/RW/RT dan mengembalikan id RT.
func (e *Env) wilayahRT(rw, rt string) int {
	e.t.Helper()
	d := int(e.ok("POST", "/wilayah", map[string]any{"level": 1, "nama": "Dusun " + rw + rt}, 201).ID())
	w := int(e.ok("POST", "/wilayah", map[string]any{"parent_id": d, "level": 2, "nama": rw}, 201).ID())
	return int(e.ok("POST", "/wilayah", map[string]any{"parent_id": w, "level": 3, "nama": rt}, 201).ID())
}

// exec / scalar: akses DB langsung dengan RLS desa env ini.
func (e *Env) exec(sql string, args ...any) {
	e.t.Helper()
	if _, err := shared.deps.DB.Exec(e.ctx(), sql, args...); err != nil {
		e.t.Fatalf("%s: %v", sql, err)
	}
}

func scalar[T any](e *Env, sql string, args ...any) T {
	e.t.Helper()
	var v T
	if err := shared.deps.DB.QueryRow(e.ctx(), sql, args...).Scan(&v); err != nil {
		e.t.Fatalf("%s: %v", sql, err)
	}
	return v
}

// ---------------------------------------------------------------- pembuat data

var nikSeq atomic.Int64

// nikBaru menghasilkan NIK 16 digit unik yang cocok dengan tanggal lahir & jenis kelamin (lolos aturan nik_tgl_lahir).
func nikBaru(tgl time.Time, jk string) string {
	day := tgl.Day()
	if jk == "P" {
		day += 40
	}
	return fmt.Sprintf("3201%02d%02d%02d%02d%04d", 0+1, day, int(tgl.Month()), tgl.Year()%100, nikSeq.Add(1)%10000)[:16]
}

// orang membuat penduduk lewat API (data awal). Mengembalikan id.
func (e *Env) orang(nama, jk, tgl string, extra map[string]any) int64 {
	e.t.Helper()
	d, err := time.Parse("2006-01-02", tgl)
	if err != nil {
		e.t.Fatal(err)
	}
	in := map[string]any{"nik": nikBaru(d, jk), "nama": nama, "jenis_kelamin": jk, "tanggal_lahir": tgl, "status_tinggal": "tetap", "wilayah_id": e.RT}
	for k, v := range extra {
		in[k] = v
	}
	return e.ok("POST", "/penduduk", in, 201).ID()
}

var kkSeq atomic.Int64

func noKKBaru() string { return fmt.Sprintf("3299%012d", kkSeq.Add(1)) }

// kk membuat KK dengan kepala yang sudah ada; mengembalikan id keluarga.
func (e *Env) kk(kepala int64) int64 {
	e.t.Helper()
	return e.ok("POST", "/keluarga", map[string]any{"no_kk": noKKBaru(), "wilayah_id": e.RT, "kepala_penduduk_id": kepala}, 201).ID()
}

func (e *Env) anggota(kk, pid int64, shdk int) {
	e.t.Helper()
	e.ok("POST", fmt.Sprintf("/keluarga/%d/anggota", kk), map[string]any{"penduduk_id": pid, "hubungan_keluarga": shdk}, 204)
}

// logKeluarga mengembalikan (kode, detail JSON) peristiwa keluarga urut id.
type kejadian struct {
	Kode   int
	Detail map[string]any
}

func (e *Env) logKeluarga(kid int64) []kejadian {
	e.t.Helper()
	rows, err := shared.deps.DB.Query(e.ctx(), "SELECT kode_peristiwa, detail FROM log_keluarga WHERE keluarga_id=$1 ORDER BY id", kid)
	if err != nil {
		e.t.Fatal(err)
	}
	defer rows.Close()
	var out []kejadian
	for rows.Next() {
		var k kejadian
		if err := rows.Scan(&k.Kode, &k.Detail); err != nil {
			e.t.Fatal(err)
		}
		out = append(out, k)
	}
	return out
}

// auditRows mengembalikan baris audit_log (aksi, data) untuk satu entitas.
type auditRow struct {
	Aksi string
	Data map[string]any
}

func (e *Env) auditRows(entitas string, id int64) []auditRow {
	e.t.Helper()
	rows, err := shared.deps.DB.Query(e.ctx(), "SELECT aksi, coalesce(data,'{}'::jsonb) FROM audit_log WHERE entitas=$1 AND entitas_id=$2 ORDER BY id", entitas, fmt.Sprint(id))
	if err != nil {
		e.t.Fatal(err)
	}
	defer rows.Close()
	var out []auditRow
	for rows.Next() {
		var a auditRow
		if err := rows.Scan(&a.Aksi, &a.Data); err != nil {
			e.t.Fatal(err)
		}
		out = append(out, a)
	}
	return out
}

// sharedQuery: QueryRow dengan RLS desa env ini (untuk Scan bebas, mis. ke pointer NULL).
func sharedQuery(e *Env, sql string, args ...any) interface{ Scan(...any) error } {
	return shared.deps.DB.QueryRow(e.ctx(), sql, args...)
}

// upload mengirim multipart (field "file" + field tambahan) sebagai pengguna env ini.
func (e *Env) upload(path, filename string, content []byte, fields map[string]string) Resp {
	e.t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	fw, err := mw.CreateFormFile("file", filename)
	if err != nil {
		e.t.Fatal(err)
	}
	fw.Write(content)
	for k, v := range fields {
		mw.WriteField(k, v)
	}
	mw.Close()
	req := httptest.NewRequest("POST", "/api/v1"+path, &buf)
	req.Header.Set("Authorization", "Bearer "+e.token)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	w := httptest.NewRecorder()
	shared.router.ServeHTTP(w, req)
	return Resp{Code: w.Code, Body: w.Body.Bytes(), t: e.t}
}

// newEnvLevel membuat pengguna dengan grup khusus desa yang hanya punya hak `level` pada modul penduduk.
func newEnvLevel(t *testing.T, level int) *Env {
	t.Helper()
	e := newEnv(t) // desa + admin; lalu ganti pengguna menjadi grup terbatas
	ctx := context.Background()
	var gid int
	if err := shared.admin.QueryRow(ctx, "INSERT INTO grup(nama, desa_id) VALUES($1,$2) RETURNING id", fmt.Sprintf("Terbatas %d", level), e.DesaID).Scan(&gid); err != nil {
		t.Fatal(err)
	}
	if _, err := shared.admin.Exec(ctx, "INSERT INTO grup_akses(grup_id, modul_id, level) SELECT $1, id, $2 FROM modul WHERE slug IN ('penduduk','wilayah')", gid, level); err != nil {
		t.Fatal(err)
	}
	var uid int64
	if err := shared.admin.QueryRow(ctx, "INSERT INTO users(username,password_hash,nama,grup_id,desa_id) VALUES($1,'x','Terbatas',$2,$3) RETURNING id",
		fmt.Sprintf("tb%d_%d", os.Getpid(), seq.Add(1)), gid, e.DesaID).Scan(&uid); err != nil {
		t.Fatal(err)
	}
	tok, err := shared.deps.Auth.NewAccess(uid, gid, e.DesaID)
	if err != nil {
		t.Fatal(err)
	}
	return &Env{t: t, DesaID: e.DesaID, UserID: uid, token: tok, RT: e.RT}
}

// newEnvZone: desa baru dengan zona waktu tertentu (Asia/Jakarta | Asia/Makassar | Asia/Jayapura).
func newEnvZone(t *testing.T, zona string) *Env {
	t.Helper()
	e := newEnv(t)
	if _, err := shared.admin.Exec(context.Background(), "UPDATE desa SET zona_waktu=$1 WHERE id=$2", zona, e.DesaID); err != nil {
		t.Fatal(err)
	}
	return e
}

// newSuper: admin platform (tanpa desa) untuk menguji modul Desa.
func newSuper(t *testing.T) *Env {
	t.Helper()
	if shared == nil {
		t.Skip("Postgres/Redis tidak tersedia")
	}
	ctx := context.Background()
	var gid int
	if err := shared.admin.QueryRow(ctx, "SELECT id FROM grup WHERE nama='Super Admin'").Scan(&gid); err != nil {
		t.Fatal(err)
	}
	var uid int64
	if err := shared.admin.QueryRow(ctx, "INSERT INTO users(username,password_hash,nama,grup_id,desa_id) VALUES($1,'x','Super',$2,NULL) RETURNING id",
		fmt.Sprintf("sa%d_%d", os.Getpid(), seq.Add(1)), gid).Scan(&uid); err != nil {
		t.Fatal(err)
	}
	tok, err := shared.deps.Auth.NewAccess(uid, gid, 0)
	if err != nil {
		t.Fatal(err)
	}
	return &Env{t: t, UserID: uid, token: tok}
}

// setClock mengunci jam aplikasi pada instan UTC tertentu (RFC3339) selama tes berjalan.
func setClock(t *testing.T, iso string) {
	t.Helper()
	ts, err := time.Parse(time.RFC3339, iso)
	if err != nil {
		t.Fatal(err)
	}
	tenant.Clock = func() time.Time { return ts }
	t.Cleanup(func() { tenant.Clock = time.Now })
}
