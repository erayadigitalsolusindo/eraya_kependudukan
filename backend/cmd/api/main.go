package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/erakependudukan/backend/internal/app"
	"github.com/erakependudukan/backend/internal/auth"
	"github.com/erakependudukan/backend/internal/config"
	"github.com/erakependudukan/backend/internal/crypt"
	"github.com/erakependudukan/backend/internal/module/aduan"
	"github.com/erakependudukan/backend/internal/module/audit"
	"github.com/erakependudukan/backend/internal/module/bantuan"
	"github.com/erakependudukan/backend/internal/module/desa"
	"github.com/erakependudukan/backend/internal/module/identity"
	"github.com/erakependudukan/backend/internal/module/kas"
	"github.com/erakependudukan/backend/internal/module/keluarga"
	"github.com/erakependudukan/backend/internal/module/kualitas"
	"github.com/erakependudukan/backend/internal/module/laporan"
	"github.com/erakependudukan/backend/internal/module/master"
	"github.com/erakependudukan/backend/internal/module/mutasi"
	"github.com/erakependudukan/backend/internal/module/pekerjaan"
	"github.com/erakependudukan/backend/internal/module/penduduk"
	"github.com/erakependudukan/backend/internal/module/pengguna"
	"github.com/erakependudukan/backend/internal/module/rumahtangga"
	"github.com/erakependudukan/backend/internal/module/silsilah"
	"github.com/erakependudukan/backend/internal/module/struktur"
	"github.com/erakependudukan/backend/internal/module/surat"
	"github.com/erakependudukan/backend/internal/module/wilayah"
	"github.com/erakependudukan/backend/internal/platform"
	"github.com/erakependudukan/backend/migrations"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

func main() {
	cfg := config.Load()
	crypt.Init(cfg.DataKey)
	if cfg.DataKey == "kunci-data-dev-ganti-di-produksi" {
		log.Print("PERINGATAN: DATA_KEY memakai nilai bawaan dev; setel DATA_KEY acak di produksi (kehilangan kunci = data terenkripsi tidak bisa dibuka)")
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	// Koneksi pemilik skema: migrasi + role runtime. Koneksi runtime: role non-superuser (RLS berlaku).
	adminURL := cfg.MigrateURL
	if adminURL == "" {
		adminURL = cfg.DatabaseURL
	}
	admin, err := platform.NewPG(ctx, adminURL)
	if err != nil {
		log.Fatalf("postgres (migrasi): %v", err)
	}
	rdb, err := platform.NewRedis(ctx, cfg.RedisURL)
	if err != nil {
		log.Fatalf("redis: %v", err)
	}
	if err := platform.Migrate(ctx, admin, migrations.FS); err != nil {
		log.Fatalf("migrate: %v", err)
	}
	if cfg.MigrateURL != "" {
		if err := platform.EnsureAppRole(ctx, admin, cfg.DatabaseURL); err != nil {
			log.Fatalf("role aplikasi: %v", err)
		}
	}
	if n, err := penduduk.EncryptLegacy(ctx, admin); err != nil {
		log.Fatalf("enkripsi data lama: %v", err)
	} else if n > 0 {
		log.Printf("enkripsi data sensitif lama: %d baris", n)
	}
	if n, err := penduduk.BackfillParentIndex(ctx, admin); err != nil {
		log.Fatalf("indeks silsilah: %v", err)
	} else if n > 0 {
		log.Printf("indeks silsilah (NIK ayah/ibu) diisi: %d baris", n)
	}
	admin.Close()
	db, err := platform.NewTenantPG(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("postgres: %v", err)
	}
	defer db.Close()
	platform.WarnIfRLSBypassed(ctx, db)
	if err := platform.EnsurePartitions(ctx, db); err != nil {
		log.Fatalf("partisi: %v", err)
	}
	go func() { // jaga partisi tahun mendatang tetap tersedia pada proses yang berjalan lama
		tk := time.NewTicker(24 * time.Hour)
		defer tk.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-tk.C:
				if err := platform.EnsurePartitions(ctx, db); err != nil {
					log.Printf("partisi: %v", err)
				}
			}
		}
	}()
	seedAdmin(ctx, cfg, db)

	deps := &app.Deps{DB: db, Auth: auth.New(cfg.JWTSecret, rdb), PDF: platform.NewGotenberg(cfg.GotenbergURL), Cache: app.NewCache(rdb)}
	id := identity.New(deps)
	// Modul fitur: tambah modul baru cukup dengan menambahkannya ke daftar ini.
	if err := master.Load(ctx, db); err != nil {
		log.Fatalf("master data: %v", err)
	}
	master.Refresh(ctx, db, time.Minute)
	modules := []app.Module{
		id, // /me
		desa.New(deps),
		pengguna.New(deps),
		surat.New(deps),
		laporan.New(deps),
		wilayah.New(deps),
		penduduk.New(deps),
		keluarga.New(deps),
		rumahtangga.New(deps),
		mutasi.New(deps),
		kas.New(deps),
		aduan.New(deps),
		bantuan.New(deps),
		audit.New(deps),
		kualitas.New(deps),
		pekerjaan.New(deps),
		master.New(deps),
		silsilah.New(deps),
		struktur.New(deps),
	}

	r := chi.NewRouter()
	r.Use(middleware.RequestID, middleware.RealIP, middleware.Logger, middleware.Recoverer, middleware.Timeout(30*time.Second))
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins: []string{cfg.CORSOrigin}, AllowedMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders: []string{"Authorization", "Content-Type", "Accept-Language", "X-Desa-ID"}, MaxAge: 300,
	}))

	id.RegisterRoot(r)
	r.Route("/api/v1", func(r chi.Router) {
		id.RegisterPublic(r)
		r.Group(func(r chi.Router) {
			r.Use(deps.Auth.Middleware, deps.Tenant)
			for _, m := range modules {
				m.Register(r)
			}
		})
	})

	srv := &http.Server{Addr: cfg.Addr, Handler: r, ReadHeaderTimeout: 5 * time.Second}
	go func() {
		<-ctx.Done()
		sc, c := context.WithTimeout(context.Background(), 10*time.Second)
		defer c()
		srv.Shutdown(sc)
	}()
	log.Printf("API berjalan di %s", cfg.Addr)
	if err := srv.ListenAndServe(); err != http.ErrServerClosed {
		log.Fatal(err)
	}
}

// seedAdmin membuat akun admin awal bila belum ada pengguna.
func seedAdmin(ctx context.Context, cfg config.Config, db *pgxpool.Pool) {
	var n int
	if err := db.QueryRow(ctx, "SELECT count(*) FROM users").Scan(&n); err != nil || n > 0 {
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(cfg.AdminPassword), bcrypt.DefaultCost)
	if err != nil {
		log.Fatalf("seed admin: %v", err)
	}
	if _, err := db.Exec(ctx, "INSERT INTO users(username,password_hash,nama,grup_id,desa_id) VALUES($1,$2,'Super Admin',(SELECT id FROM grup WHERE nama='Super Admin'),NULL)", cfg.AdminUsername, string(hash)); err != nil {
		log.Fatalf("seed admin: %v", err)
	}
	log.Printf("akun super admin awal dibuat: %s (segera ganti password)", cfg.AdminUsername)
}
