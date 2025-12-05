package dashboard

import (
	"net/http"

	jwt "github.com/appleboy/gin-jwt/v2"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"xpdisi.id/api/database"
)

type dashboardCustomerCaretData struct {
	TotalUnpaid    int64 `json:"totalUnpaid"`
	TotalReady     int64 `json:"totalReady"`
	TotalProcess   int64 `json:"totalProcess"`
	TotalTasked    int64 `json:"totalTasked"`
	TotalAssigned  int64 `json:"totalAssigned"`
	TotalPickup    int64 `json:"totalPickup"`
	TotalDelivered int64 `json:"totalDelivered"`
	TotalReturn    int64 `json:"totalReturn"`
}

func (u *Dashboard) GetDashboardCustomerCare(c *gin.Context) {
	var result dashboardCustomerCaretData

	claims := jwt.ExtractClaims(c)

	// Restrict access to authorized role only
	if claims["role"] != "cco" && claims["role"] != "operasional-mitra" {
		c.JSON(http.StatusForbidden, gin.H{"error": "You're not allowed to access this resource"})
		return
	}

	mitraID := int(claims["mitraID"].(float64))

	sql := u.db.
		Model(&database.Order{}).
		Where("mitra_id = ?", mitraID).
		Session(&gorm.Session{})

	sql.Where("status = 'preprocess' AND is_paid = FALSE").Count(&result.TotalUnpaid)
	sql.Where("status = 'preprocess' AND is_paid = TRUE").Count(&result.TotalReady)
	sql.Where("status = 'process' AND accepted = FALSE").Count(&result.TotalProcess)
	sql.Where("status = 'process' AND accepted = TRUE").Count(&result.TotalTasked)
	sql.Where("status = 'assigned'").Count(&result.TotalAssigned)
	sql.Where("status = 'pickup'").Count(&result.TotalPickup)
	sql.Where("status = 'delivered'").Count(&result.TotalDelivered)
	sql.Where("status = 'returned'").Count(&result.TotalReturn)

	c.JSON(http.StatusOK, gin.H{
		"data": result,
	})
}
