package handler

import (
    "errors"
    "math"
    "strconv"
    "strings"

    "github.com/gofiber/fiber/v3"
    "gorm.io/gorm"

    "ruangbunyi/internal/model"
    "ruangbunyi/internal/repository"
    "ruangbunyi/internal/validasi"
)

type PermintaanAlatMusik struct {
    Nama       string `json:"nama" validate:"required,max=100"`
    Jenis      string `json:"jenis" validate:"required,max=50"`
    Merek      string `json:"merek" validate:"max=50"`
    Kondisi    string `json:"kondisi" validate:"required,oneof=baik rusak_ringan rusak_berat"`
    Stok       int    `json:"stok" validate:"gte=0"`
    Keterangan string `json:"keterangan" validate:"max=500"`
}

type AlatMusikHandler struct {
    repo *repository.AlatMusikRepo
}

func NewAlatMusikHandler(r *repository.AlatMusikRepo) *AlatMusikHandler {
    return &AlatMusikHandler{repo: r}
}

func angkaQuery(c fiber.Ctx, kunci string, bawaan int) int {
    n, err := strconv.Atoi(c.Query(kunci))
    if err != nil || n < 1 {
        return bawaan
    }
    return n
}

func ambilID(c fiber.Ctx) (uint, error) {
    id, err := strconv.ParseUint(c.Params("id"), 10, 64)
    if err != nil {
        return 0, fiber.NewError(fiber.StatusBadRequest, "ID harus berupa angka")
    }
    return uint(id), nil
}

func (h *AlatMusikHandler) cariAtau404(id uint) (*model.AlatMusik, error) {
    a, err := h.repo.Cari(id)
    if errors.Is(err, gorm.ErrRecordNotFound) {
        return nil, fiber.NewError(fiber.StatusNotFound, "Alat musik tidak ditemukan")
    }
    return a, err
}

func galatValidasi(c fiber.Ctx, galat []validasi.GalatField) error {
    return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{
        "sukses": false,
        "pesan":  "Data tidak valid",
        "galat":  galat,
    })
}

// GET /api/alat-musik?cari=&jenis=&halaman=&per_halaman=
func (h *AlatMusikHandler) Daftar(c fiber.Ctx) error {
    halaman := angkaQuery(c, "halaman", 1)
    perHalaman := angkaQuery(c, "per_halaman", 10)
    if perHalaman > 100 {
        perHalaman = 100
    }

    data, total, err := h.repo.Daftar(c.Query("cari"), c.Query("jenis"), halaman, perHalaman)
    if err != nil {
        return err
    }
    return c.JSON(fiber.Map{
        "sukses": true,
        "data":   data,
        "meta": fiber.Map{
            "halaman":       halaman,
            "per_halaman":   perHalaman,
            "total":         total,
            "total_halaman": int(math.Ceil(float64(total) / float64(perHalaman))),
        },
    })
}

// GET /api/alat-musik/:id
func (h *AlatMusikHandler) Detail(c fiber.Ctx) error {
    id, err := ambilID(c)
    if err != nil {
        return err
    }
    a, err := h.cariAtau404(id)
    if err != nil {
        return err
    }
    return c.JSON(fiber.Map{"sukses": true, "data": a})
}

// POST /api/alat-musik
func (h *AlatMusikHandler) Buat(c fiber.Ctx) error {
    var req PermintaanAlatMusik
    if err := c.Bind().JSON(&req); err != nil {
        return fiber.NewError(fiber.StatusBadRequest, "Format data tidak valid")
    }
    if g := validasi.Periksa(req); g != nil {
        return galatValidasi(c, g)
    }

    a := model.AlatMusik{
        Nama: req.Nama, Jenis: req.Jenis, Merek: req.Merek,
        Kondisi: req.Kondisi, Stok: req.Stok, Keterangan: req.Keterangan,
    }
    if err := h.repo.Buat(&a); err != nil {
        return err
    }
    return c.Status(fiber.StatusCreated).JSON(fiber.Map{"sukses": true, "data": a})
}

// PUT /api/alat-musik/:id
func (h *AlatMusikHandler) Ubah(c fiber.Ctx) error {
    id, err := ambilID(c)
    if err != nil {
        return err
    }
    a, err := h.cariAtau404(id)
    if err != nil {
        return err
    }

    var req PermintaanAlatMusik
    if err := c.Bind().JSON(&req); err != nil {
        return fiber.NewError(fiber.StatusBadRequest, "Format data tidak valid")
    }
    if g := validasi.Periksa(req); g != nil {
        return galatValidasi(c, g)
    }

    a.Nama, a.Jenis, a.Merek = req.Nama, req.Jenis, req.Merek
    a.Kondisi, a.Stok, a.Keterangan = req.Kondisi, req.Stok, req.Keterangan
    if err := h.repo.Ubah(a); err != nil {
        return err
    }
    return c.JSON(fiber.Map{"sukses": true, "data": a})
}

// DELETE /api/alat-musik/:id
func (h *AlatMusikHandler) Hapus(c fiber.Ctx) error {
    id, err := ambilID(c)
    if err != nil {
        return err
    }
    if _, err := h.cariAtau404(id); err != nil {
        return err
    }
    if err := h.repo.Hapus(id); err != nil {
        if strings.Contains(strings.ToLower(err.Error()), "foreign key") {
            return fiber.NewError(fiber.StatusConflict, "Alat musik masih dipakai pada data peminjaman")
        }
        return err
    }
    return c.JSON(fiber.Map{"sukses": true, "pesan": "Alat musik dihapus"})
}
