package database

import (
	"log"
	"strings"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"ruangbunyi/internal/config"
	"ruangbunyi/internal/model"
)

// DataAwal membuat akun demo (admin dan anggota) jika belum ada.
// Nilainya dibaca dari environment variable SEED_*. Kosongkan untuk melewati.
func DataAwal(db *gorm.DB, k config.Konfigurasi) {
	buatAkun(db, "Administrator", k.SeedAdminEmail, k.SeedAdminPassword, "admin")
	buatAkun(db, "Anggota Demo", k.SeedAnggotaEmail, k.SeedAnggotaPassword, "anggota")
}

func buatAkun(db *gorm.DB, nama, email, sandi, peran string) {
	email = strings.ToLower(strings.TrimSpace(email))
	if email == "" || sandi == "" {
		return
	}

	var jumlah int64
	db.Model(&model.Pengguna{}).Where("email = ?", email).Count(&jumlah)
	if jumlah > 0 {
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(sandi), bcrypt.DefaultCost)
	if err != nil {
		log.Println("gagal membuat hash akun awal:", err)
		return
	}

	pengguna := model.Pengguna{Nama: nama, Email: email, KataSandi: string(hash), Peran: peran}
	err = db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&pengguna).Error; err != nil {
			return err
		}
		// Hanya akun berperan anggota yang punya data keanggotaan.
		if peran == "anggota" {
			anggota := model.Anggota{PenggunaID: &pengguna.ID, Nama: nama, Email: email, Status: "aktif"}
			return tx.Create(&anggota).Error
		}
		return nil
	})
	if err != nil {
		log.Println("gagal membuat akun awal:", err)
		return
	}
	log.Println("akun awal dibuat dengan peran", peran)
}
