package dashboard

import (
	"net/http"

	jwt "github.com/appleboy/gin-jwt/v2"
	"github.com/gin-gonic/gin"
	"github.com/golang-module/carbon/v2"
	"gorm.io/gorm"
	"xpdisi.id/api/database"
)

type dashboardDailyProcessData struct {
	TotalProcess int64 `json:"totalProcess"`
}

func (u *Dashboard) GetDashboardDailyProcess(c *gin.Context) {
	var result dashboardDailyProcessData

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

	MitraId := int(claims["mitraID"].(float64))

	sql := u.db.
		Model(&database.Order{}).
		Where("mitra_id = ?", MitraId).
		Session(&gorm.Session{})

	sql.Where("status = 'process'").Where("process_date BETWEEN ? AND ?", startOfCurrentDay, endOfCurrentDay).Count(&result.TotalProcess)

	c.JSON(http.StatusOK, gin.H{
		"data": result,
	})
}
