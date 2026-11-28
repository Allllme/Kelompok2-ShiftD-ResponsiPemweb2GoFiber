package validasi

import (
    "errors"
    "fmt"
    "reflect"
    "strings"

    "github.com/go-playground/validator/v10"
)

var v = func() *validator.Validate {
    x := validator.New()
    // Gunakan nama field pada tag json agar pesan sesuai dengan yang dikirim klien.
    x.RegisterTagNameFunc(func(f reflect.StructField) string {
        nama := strings.Split(f.Tag.Get("json"), ",")[0]
        if nama == "" || nama == "-" {
            return f.Name
        }
        return nama
    })
    return x
}()

type GalatField struct {
    Field string `json:"field"`
    Pesan string `json:"pesan"`
}

func pesan(fe validator.FieldError) string {
    switch fe.Tag() {
    case "required":
        return "wajib diisi"
    case "max":
        return fmt.Sprintf("maksimal %s karakter", fe.Param())
    case "min":
        return fmt.Sprintf("minimal %s karakter", fe.Param())
    case "gte":
        return fmt.Sprintf("minimal %s", fe.Param())
    case "oneof":
        return "harus salah satu dari: " + strings.ReplaceAll(fe.Param(), " ", ", ")
    case "email":
        return "format email tidak valid"
    }
    return "tidak valid"
}

// Periksa memvalidasi struct. Hasil nil berarti data valid.
func Periksa(s any) []GalatField {
    err := v.Struct(s)
    if err == nil {
        return nil
    }
    var ve validator.ValidationErrors
    if !errors.As(err, &ve) {
        return []GalatField{{Field: "-", Pesan: "data tidak valid"}}
    }
    hasil := make([]GalatField, 0, len(ve))
    for _, fe := range ve {
        hasil = append(hasil, GalatField{Field: fe.Field(), Pesan: pesan(fe)})
    }
    return hasil
}
