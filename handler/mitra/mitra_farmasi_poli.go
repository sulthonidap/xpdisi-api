package mitra

import (
	"net/http"
	"strconv"

	log "xpdisi.id/api/log"

	jwt "github.com/appleboy/gin-jwt/v2"
	"github.com/gin-gonic/gin"
	"xpdisi.id/api/database"
)

type MitraFarmasiPoliForm struct {
	ID           *int   `json:"id"`
	Name         string `json:"name" binding:"required"`
	Mitra        int    `json:"mitra" binding:"required"`
	MitraFarmasi int    `json:"mitraFarmasi" binding:"required"`
}

// AddMitraFarmasiPoli add and update mitra farmasi
func AddMitraFarmasiPoli(c *gin.Context) {
	// Bind form
	var form MitraFarmasiPoliForm
	if err := c.ShouldBind(&form); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Process request
	var err error
	var ops string
	if form.ID != nil {
		// Edit mode
		ops = "Update an mitra farmasi data: " + strconv.Itoa(*form.ID)

		var mitraFarmasiPoli database.MitraFarmasiPoli
		database.DBConn.First(&mitraFarmasiPoli, form.ID)

		mitraFarmasiPoli.MitraID = form.Mitra
		mitraFarmasiPoli.Name = form.Name

		err = database.DBConn.Save(&mitraFarmasiPoli).Error

	} else {
		// Insert mode
		ops = "Add a new mitra farmasi"
		newMitraFarmasiPoli := database.MitraFarmasiPoli{
			Name:           form.Name,
			MitraID:        form.Mitra,
			MitraFarmasiID: form.MitraFarmasi,
		}
		err = database.DBConn.Create(&newMitraFarmasiPoli).Error
	}

	if err != nil {
		log.Error(err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Activity log
	claims := jwt.ExtractClaims(c)
	database.AddActivity(
		claims["phone"].(string),
		ops,
		c)

	c.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "message": "Success add an mitra farmasi"})
}

func ListMitraFarmasiPoliByMitra(c *gin.Context) {
	var farmasis []database.MitraFarmasiPoli
	err := database.DBConn.
		Where("mitra_id = ?", c.Params.ByName("mitraId")).
		Find(&farmasis).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "data": farmasis})
}

func ListMitraFarmasiPoliByFarmasi(c *gin.Context) {
	var farmasis []database.MitraFarmasiPoli
	err := database.DBConn.
		Where("mitra_farmasi_id = ?", c.Params.ByName("farmasiId")).
		Find(&farmasis).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "data": farmasis})
}

func DeleteMitraFarmasiPoli(c *gin.Context) {
	id := c.Param("id")

	database.DBConn.Exec("DELETE FROM mitra_farmasis WHERE id = ?", id)

	err := database.DBConn.Unscoped().Delete(database.MitraFarmasiPoli{}, "id = ?", id).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Farmasi deleted successfully",
	})
}

// create struct for mitra farmasi poli
type listPoliResponse struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	FarmasiID   int    `json:"farmasi_id"`
	FarmasiName string `json:"farmasi_name"`
}

func ListPoliByMitraSlug(c *gin.Context) {
	var poli []listPoliResponse

	slug := c.Query("slug")

	err := database.DBConn.
		Model(&database.MitraFarmasiPoli{}).
		Where("m.slug = ?", slug).
		Select("mitra_farmasi_polis.id, mitra_farmasi_polis.name, f.id as farmasi_id, f.name as farmasi_name").
		Joins("LEFT JOIN mitra_farmasis f ON f.id = mitra_farmasi_polis.mitra_farmasi_id").
		Joins("LEFT JOIN mitras m ON m.id = mitra_farmasi_polis.mitra_id").
		Find(&poli).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "data": poli})
}
