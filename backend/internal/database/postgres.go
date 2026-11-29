package database

import (
	"fmt"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"ruangbunyi/internal/config"
)

// sambungPostgres dipakai saat DB_DRIVER=postgres (produksi). DATABASE_URL diutamakan bila ada.
func sambungPostgres(k config.Konfigurasi) (*gorm.DB, error) {
	dsn := k.DatabaseURL
	if dsn == "" {
		dsn = fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s TimeZone=Asia/Jakarta",
			k.DBHost, k.DBPort, k.DBUser, k.DBPassword, k.DBName, k.DBSSLMode)
	}
	return gorm.Open(postgres.Open(dsn), &gorm.Config{})
}
