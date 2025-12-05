package dashboard

import (
	"net/http"

	jwt "github.com/appleboy/gin-jwt/v2"
	"github.com/gin-gonic/gin"
	"github.com/golang-module/carbon/v2"
	"gorm.io/gorm"
	"xpdisi.id/api/database"
)

type dashboardMonthlyData struct {
	TotalDelivered int64 `json:"totalDelivered"`
	TotalReturned  int64 `json:"totalReturned"`
}

func (u *Dashboard) GetDashboardMonthly(c *gin.Context) {
	var result dashboardMonthlyData

	tz := c.Query("tz")
	if tz == "" {
		tz = "Asia/Jakarta"
	}

	// Month Start and Month End
	today := carbon.SetTimezone(tz).Now()
	startOfCurrentMonth := today.StartOfMonth().Carbon2Time()
	endOfCurrentMonth := today.EndOfMonth().Carbon2Time()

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

	sql.Where("status = 'delivered'").Where("finish_date BETWEEN ? AND ?", startOfCurrentMonth, endOfCurrentMonth).Count(&result.TotalDelivered)
	sql.Where("status = 'returned'").Where("finish_date BETWEEN ? AND ?", startOfCurrentMonth, endOfCurrentMonth).Count(&result.TotalReturned)

	c.JSON(http.StatusOK, gin.H{
		"data": result,
	})
}
