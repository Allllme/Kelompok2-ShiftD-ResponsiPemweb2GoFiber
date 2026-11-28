package config

import (
    "os"

    "github.com/joho/godotenv"
)

type Konfigurasi struct {
    Port       string
    DBHost     string
    DBPort     string
    DBUser     string
    DBPassword string
    DBName     string
    JWTSecret  string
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
    return Konfigurasi{
        Port:       ambil("PORT", ambil("APP_PORT", "3000")),
        DBHost:     ambil("DB_HOST", "127.0.0.1"),
        DBPort:     ambil("DB_PORT", "3306"),
        DBUser:     ambil("DB_USER", "root"),
        DBPassword: ambil("DB_PASSWORD", ""),
        DBName:     ambil("DB_NAME", "ruangbunyi"),
        JWTSecret:  ambil("JWT_SECRET", ""),
    }
}
