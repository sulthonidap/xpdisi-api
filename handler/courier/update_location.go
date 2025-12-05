package courier

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm/clause"
	"xpdisi.id/api/database"
)

type UpdateLocationRequest struct {
	UserID      int     `json:"userID" form:"userId" binding:"required"`
	Latitude    float64 `json:"latitude" form:"latitude" binding:"required"`
	Longitude   float64 `json:"longitude" form:"longitude" binding:"required"`
	Description string  `json:"description" form:"description"`
}

func UpdateLocation(c *gin.Context) {
	var req UpdateLocationRequest
	if err := c.ShouldBind(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": err.Error()})
		return
	}

	location := database.CourierLocation{
		UserID:      req.UserID,
		Latitude:    req.Latitude,
		Longitude:   req.Longitude,
		Description: req.Description,
	}

	err := database.DBConn.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "user_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"latitude", "longitude", "updated_at", "description"}),
	}).Create(&location).Error

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "success", "message": "Lokasi berhasil diperbarui"})
}
