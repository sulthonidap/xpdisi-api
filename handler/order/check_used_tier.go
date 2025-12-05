package order

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"xpdisi.id/api/database"
)

type usedTierForm struct {
	MitraID  int    `json:"mitra_id" form:"mitra_id"`
	Distance string `json:"distance" form:"distance"`
}

func (u *Order) CheckUsedTier(c *gin.Context) {
	var form usedTierForm
	if err := c.ShouldBind(&form); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get Detail Tier from mitra id and distance min and max
	var data database.MitraTier
	err := u.db.Where("mitra_id = ?", form.MitraID).Where("distance_min < ?", form.Distance).Where("distance_max >= ?", form.Distance).
		First(&data).Error

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": http.StatusInternalServerError, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Get route successfully",
		"data": map[string]interface{}{
			"tier_id":       data.ID,
			"price":         data.Price,
			"price_courier": data.PriceCourier,
		},
	})
}
