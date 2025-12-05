package courier

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"xpdisi.id/api/database"
)

func GetLocation(c *gin.Context) {
	userIdStr := c.Param("userId")
	userId, err := strconv.Atoi(userIdStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "userId tidak valid"})
		return
	}

	var location database.CourierLocation
	err = database.DBConn.Where("user_id = ?", userId).First(&location).Error
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "Lokasi tidak ditemukan"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":      "success",
		"userID":      location.UserID,
		"latitude":    location.Latitude,
		"longitude":   location.Longitude,
		"updatedAt":   location.UpdatedAt,
		"description": location.Description,
	})
}

func GetAllLocations(c *gin.Context) {
	var locations []database.CourierLocation
	err := database.DBConn.Preload("User").Find(&locations).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": err.Error()})
		return
	}

	results := make([]gin.H, 0, len(locations))
	for _, loc := range locations {
		results = append(results, gin.H{
			"userID":      loc.UserID,
			"fullname":    loc.User.Fullname,
			"latitude":    loc.Latitude,
			"longitude":   loc.Longitude,
			"updatedAt":   loc.UpdatedAt,
			"description": loc.Description,
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"status":    "success",
		"locations": results,
	})
}
