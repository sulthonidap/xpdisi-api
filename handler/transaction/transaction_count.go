package transaction

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type transactionCountsItem struct {
	Label string `json:"label"`
	Value int    `json:"value"`
}

func (u *Transaction) TransactionCounts(c *gin.Context) {
	search := c.Query("search")
	mitraId := c.Query("mitraId")
	dateStart := c.Query("dateStart")
	dateEnd := c.Query("dateEnd")
	status := c.QueryArray("status")

	if mitraId == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "mitraId must be provided"})
		return
	}

	sql := u.db.
		Table("orders ord").
		Joins("left join mitras m on m.id = ord.mitra_id").
		Joins("left join users u on u.id = ord.user_id").
		Select("ord.id, ord.ref_no, ord.status, ord.created_at, m.name mitra, ord.name recipient, ord.address, u.fullname courier").
		Where("ord.mitra_id = ?", mitraId)

	if dateStart != "" && dateEnd != "" {
		// Validate date range (30 days)
		timeDateStart, _ := time.Parse("2006-01-02 15:04:05", dateStart)
		timeDateEnd, _ := time.Parse("2006-01-02 15:04:05", dateEnd)
		days := int(timeDateEnd.Sub(timeDateStart).Hours() / 24)
		if days > 30 {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Date range is limited to 30 days",
			})
			return
		}
		sql = sql.Where("ord.created_at BETWEEN ? AND ?", dateStart, dateEnd)
	}

	if search != "" {
		sql = sql.Where("ord.plate_no LIKE ?", search+"%")
	}

	if len(status) > 0 {
		sql = sql.Where("ord.status IN ?", status)
	}

	sqlQuery := sql.Session(&gorm.Session{})

	var countPreprocess int64
	sqlQuery.Where("status = 'preprocess'").Count(&countPreprocess)

	var countProcess int64
	sqlQuery.Where("status = 'process'").Count(&countProcess)

	var countAssigned int64
	sqlQuery.Where("status = 'assigned'").Count(&countAssigned)

	var countTasked int64
	sqlQuery.Where("status = 'tasked'").Count(&countTasked)

	var countPickup int64
	sqlQuery.Where("status = 'pickup'").Count(&countPickup)

	var countDelivered int64
	sqlQuery.Where("status = 'delivered'").Count(&countDelivered)

	var countReturned int64
	sqlQuery.Where("status = 'returned'").Count(&countReturned)

	var countCanceled int64
	sqlQuery.Where("status = 'canceled'").Count(&countCanceled)

	c.JSON(http.StatusOK, gin.H{
		"data": []transactionCountsItem{
			{Label: "Siap diproses", Value: int(countPreprocess)},
			{Label: "Proses", Value: int(countProcess)},
			{Label: "Serah terima", Value: int(countAssigned)},
			{Label: "Penugasan", Value: int(countTasked)},
			{Label: "Pengiriman", Value: int(countPickup)},
			{Label: "Diterima", Value: int(countDelivered)},
			{Label: "Kembali", Value: int(countReturned)},
			{Label: "Cancel", Value: int(countCanceled)},
			{Label: "Total", Value: int(countPreprocess + countProcess + countAssigned + countTasked + countPickup + countDelivered + countReturned + countCanceled)},
		},
	})
}
