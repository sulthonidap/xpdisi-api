package dashboard

import (
	"net/http"
	"strconv"
	"strings"

	jwt "github.com/appleboy/gin-jwt/v2"
	"github.com/gin-gonic/gin"
	"github.com/golang-module/carbon/v2"
	"gorm.io/gorm"
	"xpdisi.id/api/database"
)

type dashboardAdminData struct {
	TotalReady          int64   `json:"totalReady"`
	TotalProcess        int64   `json:"totalProcess"`
	TotalTasked         int64   `json:"totalTasked"`
	TotalAssigned       int64   `json:"totalAssigned"`
	TotalPickup         int64   `json:"totalPickup"`
	TotalDelivered      int64   `json:"totalDelivered"`
	TotalReturn         int64   `json:"totalReturn"`
	TotalTransaction    int64   `json:"totalTransaction"`
	DateStart           string  `json:"date_start"`
	DateEnd             string  `json:"date_end"`
	TotalDaily          int64   `json:"totalDaily"`
	TotalMonthly        int64   `json:"totalMonthly"`
	TotalEarningMonthly float64 `json:"totalEarningMonthly"`
}

func (u *Dashboard) GetDashboardAdmin(c *gin.Context) {
	var result dashboardAdminData

	claims := jwt.ExtractClaims(c)

	// Restrict access to authorized role only
	if claims["role"] != "admin" && claims["role"] != "finance" {
		c.JSON(http.StatusForbidden, gin.H{"error": "You're not allowed to access this resource"})
		return
	}

	tz := c.Query("tz")
	if tz == "" {
		tz = "Asia/Jakarta"
	}

	// Day Start and Day End
	// Month Start and Month End
	today := carbon.SetTimezone(tz).Now()
	startOfCurrentDay := today.StartOfDay().Carbon2Time()
	endOfCurrentDay := today.EndOfDay().Carbon2Time()
	startOfCurrentMonth := today.StartOfMonth().Carbon2Time()
	endOfCurrentMonth := today.EndOfMonth().Carbon2Time()

	sql := u.db.
		Model(&database.Order{}).
		Session(&gorm.Session{})

	// Daftar mitra yang dikecualikan dari perhitungan earning
	// Bisa diambil dari query parameter atau konfigurasi
	excludeMitra := c.Query("exclude_mitra")
	var excludedMitraIDs []int

	if excludeMitra != "" {
		// Parse comma-separated mitra IDs
		// Contoh: ?exclude_mitra=1,2,3
		mitraIDStrings := strings.Split(excludeMitra, ",")
		for _, idStr := range mitraIDStrings {
			if id, err := strconv.Atoi(strings.TrimSpace(idStr)); err == nil {
				excludedMitraIDs = append(excludedMitraIDs, id)
			}
		}
	}

	// Default excluded mitra IDs (bisa dipindah ke config)
	if len(excludedMitraIDs) == 0 {
		excludedMitraIDs = []int{13} // Ganti dengan ID mitra yang ingin dikecualikan
	}

	sql.Where("status = 'preprocess'").Count(&result.TotalReady)
	sql.Where("status = 'process'").Count(&result.TotalProcess)
	sql.Where("status = 'tasked'").Count(&result.TotalTasked)
	sql.Where("status = 'assigned'").Count(&result.TotalAssigned)
	sql.Where("status = 'pickup'").Count(&result.TotalPickup)
	sql.Where("status = 'delivered'").Count(&result.TotalDelivered)
	sql.Where("status = 'returned'").Count(&result.TotalReturn)
	sql.Where("created_at BETWEEN ? AND ? AND mitra_id NOT IN ?", startOfCurrentMonth, endOfCurrentMonth, excludedMitraIDs).Count(&result.TotalMonthly)
	sql.Where("created_at BETWEEN ? AND ? AND mitra_id NOT IN ?", startOfCurrentDay, endOfCurrentDay, excludedMitraIDs).Count(&result.TotalDaily)
	sql.Count(&result.TotalTransaction)

	u.db.Model(&database.Order{}).
		Where("created_at BETWEEN ? AND ? AND is_paid = ? AND mitra_id NOT IN ?", startOfCurrentMonth, endOfCurrentMonth, true, excludedMitraIDs).
		Select("COALESCE(SUM(product_price), 0)").
		Scan(&result.TotalEarningMonthly)
	c.JSON(http.StatusOK, gin.H{
		"data": result,
	})

}
