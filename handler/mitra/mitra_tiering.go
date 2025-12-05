package mitra

import (
	"net/http"
	"strconv"

	log "xpdisi.id/api/log"

	jwt "github.com/appleboy/gin-jwt/v2"
	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
	"xpdisi.id/api/database"
)

type mitraTieringForm struct {
	ID           *int            `json:"id"`
	Name         string          `json:"name" binding:"required"`
	DistanceMin  float64         `json:"distanceMin" binding:"required"`
	DistanceMax  float64         `json:"distanceMax" binding:"required"`
	Price        decimal.Decimal `json:"price" binding:"required"`
	PriceCourier decimal.Decimal `json:"priceCourier" binding:"required"`
	Mitra        int             `json:"mitra" binding:"required"`
}

// AddMitraTiering add and update mitra tiering
func AddMitraTiering(c *gin.Context) {
	// Bind form
	var form mitraTieringForm
	if err := c.ShouldBind(&form); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Process request
	var err error
	var ops string
	if form.ID != nil {
		// Edit mode
		ops = "Update an mitra tiering data: " + strconv.Itoa(*form.ID)

		var mitraTiering database.MitraTier
		database.DBConn.First(&mitraTiering, form.ID)

		mitraTiering.MitraID = form.Mitra
		mitraTiering.Name = form.Name
		mitraTiering.DistanceMin = form.DistanceMin
		mitraTiering.DistanceMax = form.DistanceMax
		mitraTiering.Price = form.Price
		mitraTiering.PriceCourier = form.PriceCourier

		err = database.DBConn.Save(&mitraTiering).Error

	} else {
		// Insert mode
		ops = "Add a new mitra tiering"
		newMitraTiering := database.MitraTier{
			Name:         form.Name,
			DistanceMin:  form.DistanceMin,
			DistanceMax:  form.DistanceMax,
			Price:        form.Price,
			PriceCourier: form.PriceCourier,
			MitraID:      form.Mitra,
		}
		err = database.DBConn.Create(&newMitraTiering).Error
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

	c.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "message": "Success add an mitra tiering"})
}

func ListTieringByMitra(c *gin.Context) {
	var tierings []database.MitraTier
	err := database.DBConn.
		Where("mitra_id = ?", c.Params.ByName("mitraId")).
		Find(&tierings).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "data": tierings})
}

func DeleteTier(c *gin.Context) {
	id := c.Param("id")

	database.DBConn.Exec("DELETE FROM mitra_tiers WHERE id = ?", id)

	err := database.DBConn.Unscoped().Delete(database.MitraTier{}, "id = ?", id).Error
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Tier deleted successfully",
	})
}

func GetTier(c *gin.Context) {
	id := c.Param("id")

	var tier database.MitraTier
	err := database.DBConn.
		Where("id =?", id).
		First(&tier).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Create response without Mitra field
	response := gin.H{
		"status": http.StatusOK,
		"data": gin.H{
			"id":           tier.ID,
			"name":         tier.Name,
			"distanceMin":  tier.DistanceMin,
			"distanceMax":  tier.DistanceMax,
			"price":        tier.Price,
			"priceCourier": tier.PriceCourier,
			// Mitra field removed
		},
	}
	c.JSON(http.StatusOK, response)
}

func EditTier(c *gin.Context) {
    id := c.Param("id")

    var updateData struct {
        Name         string          `json:"name" binding:"required"`
        DistanceMin  float64         `json:"distanceMin" binding:"required"`
        DistanceMax  float64         `json:"distanceMax" binding:"required"`
        Price        decimal.Decimal `json:"price" binding:"required"`
        PriceCourier decimal.Decimal `json:"priceCourier" binding:"required"`
    }
    
    if err := c.ShouldBind(&updateData); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    err := database.DBConn.Model(&database.MitraTier{}).
        Where("id = ?", id).
        Updates(map[string]interface{}{
            "name":          updateData.Name,
            "distance_min":  updateData.DistanceMin,
            "distance_max":  updateData.DistanceMax,
            "price":         updateData.Price,
            "price_courier": updateData.PriceCourier,
        }).Error

    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }

    // Activity log
    claims := jwt.ExtractClaims(c)
    database.AddActivity(
        claims["phone"].(string),
        "Update tier data: "+id,
        c)

    c.JSON(http.StatusOK, gin.H{
        "status":  http.StatusOK,
        "message": "Tier updated successfully",
    })
}
