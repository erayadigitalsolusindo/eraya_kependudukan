package config

import "os"

type Config struct {
	Addr          string
	DatabaseURL   string // koneksi runtime (role non-superuser agar RLS berlaku)
	MigrateURL    string // koneksi pemilik skema untuk migrasi & pembuatan role; kosong = pakai DatabaseURL
	RedisURL      string
	JWTSecret     string
	DataKey       string // kunci induk enkripsi data sensitif (kunci per-NIK diturunkan darinya)
	AdminUsername string
	AdminPassword string
	CORSOrigin    string
	GotenbergURL  string // layanan PDF (opsional); kosong = PDF server dinonaktifkan, klien memakai cetak browser
}

func get(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}

func Load() Config {
	return Config{
		Addr:          get("APP_ADDR", ":8080"),
		DatabaseURL:   get("DATABASE_URL", "postgres://era_app:era_app@localhost:5433/erakependudukan?sslmode=disable"),
		MigrateURL:    get("MIGRATE_DATABASE_URL", "postgres://era:era@localhost:5433/erakependudukan?sslmode=disable"),
		RedisURL:      get("REDIS_URL", "redis://localhost:6380/0"),
		JWTSecret:     get("JWT_SECRET", "ganti-di-produksi"),
		DataKey:       get("DATA_KEY", "kunci-data-dev-ganti-di-produksi"),
		AdminUsername: get("ADMIN_USERNAME", "admin"),
		AdminPassword: get("ADMIN_PASSWORD", "admin123"),
		CORSOrigin:    get("CORS_ORIGIN", "http://localhost:5173"),
		GotenbergURL:  get("GOTENBERG_URL", ""),
	}
}
