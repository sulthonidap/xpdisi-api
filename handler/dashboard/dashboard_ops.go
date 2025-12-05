package dashboard

import (
	"net/http"

	jwt "github.com/appleboy/gin-jwt/v2"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"xpdisi.id/api/database"
)

type dashboardopstData struct {
	TotalUnpaid    int64 `json:"totalUnpaid"`
	TotalReady     int64 `json:"totalReady"`
	TotalProcess   int64 `json:"totalProcess"`
	TotalTasked    int64 `json:"totalTasked"`
	TotalAssigned  int64 `json:"totalAssigned"`
	TotalPickup    int64 `json:"totalPickup"`
	TotalDelivered int64 `json:"totalDelivered"`
	TotalReturn    int64 `json:"totalReturn"`
}

type MitraOrderCount struct {
	Name          string `json:"name"`
	TotalOrder    int64  `json:"total_order"`
	TotalBerjalan int64  `json:"total_berjalan"`
	Diterima      int64  `json:"diterima"`
	Pengiriman    int64  `json:"pengiriman"`
	Serahterima   int64  `json:"serahterima"`
	Process       int64  `json:"process"`
}

type KurirAssignedCount struct {
	Name          string `json:"name"`
	TotalAssigned int64  `json:"total_assigned"`
}

type KurirMitraOrder struct {
	MitraName   string `json:"mitra_name"`
	TotalOrder  int64  `json:"total_order"`
	Diterima    int64  `json:"diterima"`
	Pengiriman  int64  `json:"pengiriman"`
	Serahterima int64  `json:"serahterima"`
	Process     int64  `json:"process"`
}

type KurirWithMitraOrders struct {
	KurirName string            `json:"kurir_name"`
	Mitras    []KurirMitraOrder `json:"mitras"`
}

func (u *Dashboard) GetDashboardops(c *gin.Context) {
	var result dashboardopstData

	claims := jwt.ExtractClaims(c)

	// Restrict access to authorized role only
	if claims["role"] != "operasional" && claims["role"] != "koordinator-kurir" {
		c.JSON(http.StatusForbidden, gin.H{"error": "You're not allowed to access this resource"})
		return
	}

	sql := u.db.
		Model(&database.Order{}).
		Session(&gorm.Session{})

	sql.Where("status = 'preprocess' AND is_paid = FALSE").Count(&result.TotalUnpaid)
	sql.Where("status = 'preprocess' AND is_paid = TRUE").Count(&result.TotalReady)
	sql.Where("status = 'process' AND accepted = FALSE").Count(&result.TotalProcess)
	sql.Where("status = 'tasked'").Count(&result.TotalTasked)
	sql.Where("status = 'assigned'").Count(&result.TotalAssigned)
	sql.Where("status = 'pickup'").Count(&result.TotalPickup)
	sql.Where("status = 'delivered'").Count(&result.TotalDelivered)
	sql.Where("status = 'returned'").Count(&result.TotalReturn)

	c.JSON(http.StatusOK, gin.H{
		"data": result,
	})
}

func (u *Dashboard) MitraActivity(c *gin.Context) {
	var results []MitraOrderCount
	// Query utama: ambil nama mitra, total order hari ini, dan total berjalan hari ini
	err := u.db.Table("mitras m").
		Select(`m.name, 
            COUNT(CASE WHEN (o.status != 'preprocess' OR o.is_paid = TRUE) AND o.status != 'canceled' THEN o.id END) as total_order, 
            SUM(CASE WHEN (o.status != 'preprocess' OR o.is_paid = TRUE) AND o.status NOT IN ('returned','cancel','delivered','canceled') AND o.id IS NOT NULL THEN 1 ELSE 0 END) as total_berjalan,
            COUNT(CASE WHEN o.status = 'assigned' THEN o.id END) as serahterima,
            COUNT(CASE WHEN o.status = 'pickup' THEN o.id END) as pengiriman,
            COUNT(CASE WHEN o.status = 'delivered' THEN o.id END) as diterima,
            COUNT(CASE WHEN o.status = 'process' THEN o.id END) as process`).
		Joins("INNER JOIN orders o ON o.mitra_id = m.id AND DATE(o.created_at) = CURDATE()").
		Group("m.id, m.name").
		Order("total_order DESC").
		Scan(&results).Error

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": results,
	})
}

func (u *Dashboard) KurirActivity(c *gin.Context) {
	// Flat result dari query
	type flatResult struct {
		KurirName   string
		MitraName   string
		TotalOrder  int64
		Diterima    int64
		Pengiriman  int64
		Serahterima int64
		Process     int64
	}
	var flatResults []flatResult
	err := u.db.Table("users usr").
		Select(`usr.fullname as kurir_name, m.name as mitra_name, 
            COUNT(o.id) as total_order,
            COUNT(CASE WHEN o.status = 'assigned' THEN o.id END) as serahterima,
            COUNT(CASE WHEN o.status = 'pickup' THEN o.id END) as pengiriman,
            COUNT(CASE WHEN o.status = 'delivered' THEN o.id END) as diterima,
            COUNT(CASE WHEN o.status = 'process' THEN o.id END) as process`).
		Joins("LEFT JOIN orders o ON o.user_id = usr.id AND DATE(o.created_at) = CURDATE()").
		Joins("LEFT JOIN mitras m ON m.id = o.mitra_id").
		Where("usr.role = ?", "kurir").
		Group("usr.id, usr.fullname, m.id, m.name").
		Scan(&flatResults).Error

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Gabungkan ke dalam array per kurir
	kurirMap := make(map[string][]KurirMitraOrder)
	for _, row := range flatResults {
		if row.MitraName == "" && row.TotalOrder == 0 {
			continue // skip jika tidak ada mitra dan order
		}
		kurirMap[row.KurirName] = append(kurirMap[row.KurirName], KurirMitraOrder{
			MitraName:   row.MitraName,
			TotalOrder:  row.TotalOrder,
			Diterima:    row.Diterima,
			Pengiriman:  row.Pengiriman,
			Serahterima: row.Serahterima,
			Process:     row.Process,
		})
	}
	var result []KurirWithMitraOrders
	for kurir, mitras := range kurirMap {
		result = append(result, KurirWithMitraOrders{
			KurirName: kurir,
			Mitras:    mitras,
		})
	}

	c.JSON(http.StatusOK, gin.H{"data": result})
}
