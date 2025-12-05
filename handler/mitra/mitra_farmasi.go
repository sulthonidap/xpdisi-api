package mitra

import (
	"net/http"
	"strconv"

	log "xpdisi.id/api/log"

	jwt "github.com/appleboy/gin-jwt/v2"
	"github.com/gin-gonic/gin"
	"xpdisi.id/api/database"
)

type mitraFarmasiForm struct {
	ID    *int   `json:"id"`
	Name  string `json:"name" binding:"required"`
	Mitra int    `json:"mitra" binding:"required"`
}

// AddMitraFarmasi add and update mitra farmasi
func AddMitraFarmasi(c *gin.Context) {
	// Bind form
	var form mitraFarmasiForm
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

		var mitraFarmasi database.MitraFarmasi
		database.DBConn.First(&mitraFarmasi, form.ID)

		mitraFarmasi.MitraID = form.Mitra
		mitraFarmasi.Name = form.Name

		err = database.DBConn.Save(&mitraFarmasi).Error

	} else {
		// Insert mode
		ops = "Add a new mitra farmasi"
		newMitraFarmasi := database.MitraFarmasi{
			Name:    form.Name,
			MitraID: form.Mitra,
		}
		err = database.DBConn.Create(&newMitraFarmasi).Error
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

func ListFarmasiByMitra(c *gin.Context) {
	var farmasis []database.MitraFarmasi
	err := database.DBConn.
		Where("mitra_id = ?", c.Params.ByName("mitraId")).
		Find(&farmasis).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "data": farmasis})
}

func ViewMitraFarmasi(c *gin.Context) {
	id := c.Param("id")
	var data database.MitraFarmasi
	err := database.DBConn.
		Where("id = ?", id).Find(&data).Error
	if err != nil {
		log.Error(err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "data": data})
}

func DeleteFarmasi(c *gin.Context) {
	id := c.Param("id")

	database.DBConn.Exec("DELETE FROM mitra_farmasis WHERE id = ?", id)

	err := database.DBConn.Unscoped().Delete(database.MitraFarmasi{}, "id = ?", id).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Farmasi deleted successfully",
	})
}
