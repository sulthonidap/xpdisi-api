package dashboard

import (
	"net/http"

	jwt "github.com/appleboy/gin-jwt/v2"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"xpdisi.id/api/database"
)

type dashboardMitratData struct {
	TotalReady     int64 `json:"totalReady"`
	TotalProcess   int64 `json:"totalProcess"`
	TotalAssigned  int64 `json:"totalAssigned"`
	TotalPickup    int64 `json:"totalPickup"`
	TotalDelivered int64 `json:"totalDelivered"`
	TotalReturn    int64 `json:"totalReturn"`
}

func (u *Dashboard) GetDashboardMitra(c *gin.Context) {
	var result dashboardMitratData

	claims := jwt.ExtractClaims(c)

	// Restrict access to authorized role only
	if claims["role"] != "mitra" && claims["role"] != "mitmanajemen" {
		c.JSON(http.StatusForbidden, gin.H{"error": "You're not allowed to access this resource"})
		return
	}

	mitraID := int(claims["mitraID"].(float64))

	sql := u.db.
		Model(&database.Order{}).
		Where("mitra_id = ?", mitraID).
		Session(&gorm.Session{})

	sql.Where("status = 'preprocess' AND is_paid = TRUE").Count(&result.TotalReady)
	sql.Where("status = 'process'").Count(&result.TotalProcess)
	sql.Where("status = 'assigned'").Count(&result.TotalAssigned)
	sql.Where("status = 'pickup'").Count(&result.TotalPickup)
	sql.Where("status = 'delivered'").Count(&result.TotalDelivered)
	sql.Where("status = 'returned'").Count(&result.TotalReturn)

	c.JSON(http.StatusOK, gin.H{
		"data": result,
	})
}
