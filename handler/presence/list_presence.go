package presence

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"xpdisi.id/api/database"
)

func ListCCOPresence(c *gin.Context) {

	dateStart := c.Query("dateStart")
	dateEnd := c.Query("dateEnd")
	mitraID := c.Query("mitraID")

	// Get data presence cco
	var data []database.Presence
	query := database.DBConn.
		Preload("User").
		Preload("Mitra")

	if dateStart != "" && dateEnd != "" {
		query = query.Where("created_at BETWEEN ? AND ?", dateStart, dateEnd)
	}

	if mitraID != "" {
		query = query.Where("mitra_id = ?", mitraID)
	}

	if err := query.Find(&data).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": http.StatusInternalServerError, "error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "data": data})
}

func ListCourierPresence(c *gin.Context) {

	dateStart := c.Query("dateStart")
	dateEnd := c.Query("dateEnd")
	mitraID := c.Query("mitraID")

	// Get data presence cco
	var data []database.CourierPresence
	query := database.DBConn.Preload("User").Preload("Mitra")

	if dateStart != "" && dateEnd != "" {
		query = query.Where("created_at BETWEEN ? AND ?", dateStart, dateEnd)
	}

	if mitraID != "" {
		query = query.Where("mitra_id = ?", mitraID)
	}

	if err := query.Find(&data).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": http.StatusInternalServerError, "error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "data": data})
}
