package auth

import (
	"errors"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Klaim adalah isi (payload) token. Jangan masukkan data rahasia karena
// payload JWT hanya di-encode, tidak dienkripsi.
type Klaim struct {
	Peran     string `json:"peran"`
	AnggotaID uint   `json:"anggota_id"` // 0 jika akun tidak punya data anggota (mis. admin)
	jwt.RegisteredClaims
}

func TerbitkanToken(idPengguna uint, peran string, anggotaID uint, rahasia string, ttlMenit int) (string, error) {
	sekarang := time.Now()
	klaim := Klaim{
		Peran:     peran,
		AnggotaID: anggotaID,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   strconv.FormatUint(uint64(idPengguna), 10),
			IssuedAt:  jwt.NewNumericDate(sekarang),
			ExpiresAt: jwt.NewNumericDate(sekarang.Add(time.Duration(ttlMenit) * time.Minute)),
			Issuer:    "ruangbunyi-api",
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, klaim)
	return token.SignedString([]byte(rahasia))
}

// PeriksaToken memverifikasi tanda tangan dan masa berlaku token.
func PeriksaToken(nilaiToken, rahasia string) (*Klaim, error) {
	token, err := jwt.ParseWithClaims(
		nilaiToken,
		&Klaim{},
		func(t *jwt.Token) (any, error) { return []byte(rahasia), nil },
		jwt.WithValidMethods([]string{"HS256"}),
	)
	if err != nil {
		return nil, err
	}
	klaim, ok := token.Claims.(*Klaim)
	if !ok || !token.Valid {
		return nil, errors.New("token tidak valid")
	}
	return klaim, nil
}
