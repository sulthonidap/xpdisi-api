package dashboard

import (
	"net/http"

	jwt "github.com/appleboy/gin-jwt/v2"
	"github.com/gin-gonic/gin"
	"github.com/golang-module/carbon/v2"
	"gorm.io/gorm"
	"xpdisi.id/api/database"
)

type dashboardMonthlyPendingData struct {
	TotalPending int64 `json:"totalPending"`
}

func (u *Dashboard) GetDashboardMonthlyPending(c *gin.Context) {
	var result dashboardMonthlyPendingData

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

	sql.Where("status = 'pickup' AND is_pending = TRUE").
		Where("pending_date BETWEEN ? AND ?", startOfCurrentMonth, endOfCurrentMonth).
		Count(&result.TotalPending)

	c.JSON(http.StatusOK, gin.H{
		"data": result,
	})
}
