package dashboard

import (
	"net/http"

	jwt "github.com/appleboy/gin-jwt/v2"
	"github.com/gin-gonic/gin"
	"github.com/golang-module/carbon/v2"
	"gorm.io/gorm"
	"xpdisi.id/api/database"
)

type dashboardKurirData struct {
	TotalAssigned  int64 `json:"totalAssigned"`
	TotalPickup    int64 `json:"totalPickup"`
	TotalDelivered int64 `json:"totalDelivered"`
	TotalReturn    int64 `json:"totalReturn"`
}

func (u *Dashboard) GetDashboardKurir(c *gin.Context) {
	var result dashboardKurirData

	tz := c.Query("tz")
	if tz == "" {
		tz = "Asia/Jakarta"
	}

	// Day Start and Day End
	today := carbon.SetTimezone(tz).Now()
	startOfCurrentDay := today.StartOfDay().Carbon2Time()
	endOfCurrentDay := today.EndOfDay().Carbon2Time()

	claims := jwt.ExtractClaims(c)

	// Restrict access to authorized role only
	if claims["role"] != "kurir" {
		c.JSON(http.StatusForbidden, gin.H{"error": "You're not allowed to access this resource"})
		return
	}

	userId := int(claims["id"].(float64))

	sql := u.db.
		Model(&database.Order{}).
		Where("user_id = ?", userId).
		Session(&gorm.Session{})

	sql.Where("status = 'assigned'").Where("assigned_date BETWEEN ? AND ?", startOfCurrentDay, endOfCurrentDay).Count(&result.TotalAssigned)
	sql.Where("status = 'pickup'").Where("pickup_date BETWEEN ? AND ?", startOfCurrentDay, endOfCurrentDay).Count(&result.TotalPickup)
	sql.Where("status = 'delivered'").Where("finish_date BETWEEN ? AND ?", startOfCurrentDay, endOfCurrentDay).Count(&result.TotalDelivered)
	sql.Where("status = 'returned'").Where("finish_date BETWEEN ? AND ?", startOfCurrentDay, endOfCurrentDay).Count(&result.TotalReturn)

	c.JSON(http.StatusOK, gin.H{
		"data": result,
	})
}
