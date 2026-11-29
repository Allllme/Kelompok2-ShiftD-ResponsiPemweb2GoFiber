package database

import (
	"fmt"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"

	"ruangbunyi/internal/config"
	"ruangbunyi/internal/model"
)

func Sambung(k config.Konfigurasi) (*gorm.DB, error) {
	if k.DBDriver == "postgres" {
		return sambungPostgres(k)
	}
	return sambungMySQL(k)
}

func sambungMySQL(k config.Konfigurasi) (*gorm.DB, error) {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		k.DBUser, k.DBPassword, k.DBHost, k.DBPort, k.DBName)
	return gorm.Open(mysql.Open(dsn), &gorm.Config{})
}

// Migrasi membuat atau memperbarui tabel. Tambahkan model baru ke dalam daftar ini.
func Migrasi(db *gorm.DB) error {
	return db.AutoMigrate(
		&model.AlatMusik{},      // Alma
		&model.Pengguna{},       // Ramadhanu
		&model.Anggota{},        // Ramadhanu
		&model.PeminjamanAlat{}, // Thufail
	)
}
