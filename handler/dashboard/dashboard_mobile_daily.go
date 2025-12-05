package dashboard

import (
	"net/http"

	jwt "github.com/appleboy/gin-jwt/v2"
	"github.com/gin-gonic/gin"
	"github.com/golang-module/carbon/v2"
	"gorm.io/gorm"
	"xpdisi.id/api/database"
)

type dashboardDailyData struct {
	DateStart     string `json:"date_start"`
	DateEnd       string `json:"date_end"`
	TotalAssigned int64  `json:"totalAssigned"`
	TotalPickup   int64  `json:"totalPickup"`
	TotalFinished int64  `json:"totalFinished"`
}

type orderDailyData struct {
	DateStart string `json:"date_start"`
	DateEnd   string `json:"date_end"`
	Total     int64  `json:"total"`
}

func (u *Dashboard) GetDashboardDaily(c *gin.Context) {
	var result dashboardDailyData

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
	sql.Where("status IN ('delivered','returned')").Where("finish_date BETWEEN ? AND ?", startOfCurrentDay, endOfCurrentDay).Count(&result.TotalFinished)

	c.JSON(http.StatusOK, gin.H{
		"data": result,
	})
}
