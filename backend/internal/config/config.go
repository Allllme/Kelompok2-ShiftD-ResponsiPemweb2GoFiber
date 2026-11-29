package config

import (
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Konfigurasi struct {
	Port        string
	DBHost      string
	DBPort      string
	DBUser      string
	DBPassword  string
	DBName      string
	JWTSecret   string
	DBDriver    string
	DatabaseURL string
	DBSSLMode   string
	FrontendDir string
	JWTTTLMenit int // masa berlaku token (menit)

	// Akun demo yang dibuat otomatis saat aplikasi pertama kali jalan (kosongkan untuk melewati).
	SeedAdminEmail      string
	SeedAdminPassword   string
	SeedAnggotaEmail    string
	SeedAnggotaPassword string
}

func ambil(kunci, bawaan string) string {
	if v := os.Getenv(kunci); v != "" {
		return v
	}
	return bawaan
}

// Muat membaca konfigurasi dari environment variable (dan berkas .env bila ada).
// Hosting tertentu memakai PORT, sebagian lain APP_PORT.
func Muat() Konfigurasi {
	_ = godotenv.Load()

	ttl, err := strconv.Atoi(ambil("JWT_TTL_MENIT", "120"))
	if err != nil || ttl < 1 {
		ttl = 120
	}

	return Konfigurasi{
		Port:        ambil("PORT", ambil("APP_PORT", "3000")),
		DBHost:      ambil("DB_HOST", "127.0.0.1"),
		DBPort:      ambil("DB_PORT", "3306"),
		DBUser:      ambil("DB_USER", "root"),
		DBPassword:  ambil("DB_PASSWORD", ""),
		DBName:      ambil("DB_NAME", "ruangbunyi"),
		JWTSecret:   ambil("JWT_SECRET", ""),
		DBDriver:    ambil("DB_DRIVER", "mysql"),
		DatabaseURL: ambil("DATABASE_URL", ""),
		DBSSLMode:   ambil("DB_SSLMODE", "disable"),
		FrontendDir: ambil("FRONTEND_DIR", "../frontend/dist"),
		JWTTTLMenit: ttl,

		SeedAdminEmail:      ambil("SEED_ADMIN_EMAIL", ""),
		SeedAdminPassword:   ambil("SEED_ADMIN_PASSWORD", ""),
		SeedAnggotaEmail:    ambil("SEED_ANGGOTA_EMAIL", ""),
		SeedAnggotaPassword: ambil("SEED_ANGGOTA_PASSWORD", ""),
	}
}
