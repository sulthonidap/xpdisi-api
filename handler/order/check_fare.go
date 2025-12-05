package order

import (
	"math"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"xpdisi.id/api/database"
)

type checkFareForm struct {
	MitraID  int    `json:"mitra_id" form:"mitra_id"`
	Distance string `json:"distance" form:"distance"` // Assumed as string, will convert it to float64
}

var storedFinalPrice float64 // Variabel global untuk menyimpan finalPrice

func (u *Order) CheckFare(c *gin.Context) {
	var form checkFareForm
	if err := c.ShouldBind(&form); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Data yang dimasukkan tidak valid"})
		return
	}

	// Convert Distance to float64
	distance, err := strconv.ParseFloat(form.Distance, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Jarak tidak valid"})
		return
	}

	// Bulatkan distance ke atas
	distance = math.Ceil(distance)

	// Validasi jarak minimum
	if distance <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Jarak harus lebih dari 0"})
		return
	}

	// Get Fare data from mitra id
	var data database.Mitra
	err = u.db.Where("id = ?", form.MitraID).First(&data).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Data mitra tidak ditemukan"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data mitra"})
		return
	}

	// Calculate final price
	var finalPrice float64
	if distance <= data.FareDistanceMin {
		finalPrice = data.FarePriceMin.InexactFloat64()
	} else {
		// Extra distance
		extraDistance := distance - data.FareDistanceMin
		finalPrice = data.FarePriceMin.InexactFloat64() + (extraDistance * data.FarePricePerKM.InexactFloat64())
	}

	// Simpan nilai finalPrice tanpa pembulatan
	FinalPricePasstoAnother(finalPrice)

	c.JSON(http.StatusOK, gin.H{
		"status": http.StatusOK,
		"pesan":  "Berhasil mendapatkan data tarif",
		"data": map[string]interface{}{
			"fareDistanceMin":   data.FareDistanceMin,
			"farePriceMin":      data.FarePriceMin,
			"fareDistancePerKM": data.FareDistancePerKM,
			"farePricePerKM":    data.FarePricePerKM,
			"distance":          distance,
			"finalPrice":        storedFinalPrice, // Menggunakan nilai yang disimpan
		},
	})
}

// Fungsi ini hanya menyimpan nilai finalPrice tanpa pembulatan
// Fungsi ini menyimpan nilai finalPrice dengan pembulatan ke ribuan terdekat
func FinalPricePasstoAnother(value float64) {
    // Pembulatan ke ribuan terdekat ke atas
    roundedValue := math.Ceil(value/1000) * 1000
    storedFinalPrice = roundedValue
}

// Fungsi untuk mendapatkan nilai finalPrice yang tersimpan
func GetStoredFinalPrice() float64 {
	return storedFinalPrice
}
