package transaction

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/golang-module/carbon/v2"
	"xpdisi.id/api/database"
)

type listRekapKurirdailyItem struct {
	ID        int64  `json:"id"`
	Fullname  string `json:"fullname"`
	Mitra     string `json:"mitra"`
	Assigned  int64  `json:"assigned"`
	Pickup    int64  `json:"pickup"`
	Delivered int64  `json:"delivered"`
	Returned  int64  `json:"returned"`
	Absent    int64  `json:"absent"`
}

func (u *Transaction) ListRekapKurirDaily(c *gin.Context) {
	rekapKurir := []listRekapKurirdailyItem{}

	dateStart := c.Query("dateStart")
	dateEnd := c.Query("dateEnd")
	MitraID := c.Query("mitraID")

	// Get courier's daily delivery
	sqlQuery := `
	SELECT
		u.id, 
		u.fullname,
		m.name AS mitra,
		(
			SELECT COUNT(*) 
			FROM orders AS ord
			WHERE ord.user_id = u.id
				AND ord.status = 'assigned'
				AND ord.assigned_date BETWEEN ? AND ?
		) AS assigned,
		(
			SELECT COUNT(*)
			FROM orders AS ord 
			WHERE ord.user_id = u.id
				AND ord.status = 'pickup'
				AND ord.pickup_date BETWEEN ? AND ?
		) AS pickup,
		(
			SELECT COUNT(*)
			FROM orders AS ord
			WHERE ord.user_id = u.id
				AND ord.status = 'delivered'
				AND ord.finish_date BETWEEN ? AND ?
		) AS delivered,
		(
			SELECT COUNT(*)
			FROM orders AS ord
			WHERE ord.user_id = u.id
				AND ord.status = 'returned'
				AND ord.finish_date BETWEEN ? AND ?
		) AS returned,
		(
			SELECT COUNT(DISTINCT DATE(ord.finish_date))
			FROM orders AS ord
			WHERE ord.user_id = u.id
				AND ord.status = 'delivered'
				AND ord.finish_date BETWEEN ? AND ?
		) AS absent
	FROM users AS u
	LEFT JOIN mitras AS m ON m.id = u.mitra_id
	WHERE u.role = 'kurir'
`

	if MitraID == "all" {
		u.db.Raw(sqlQuery,
			dateStart, dateEnd,
			dateStart, dateEnd,
			dateStart, dateEnd,
			dateStart, dateEnd,
			dateStart, dateEnd,
		).Scan(&rekapKurir)
	} else {
		if len(MitraID) > 0 {
			sqlQuery += " AND u.mitra_id = ?"
			u.db.Raw(sqlQuery,
				dateStart, dateEnd,
				dateStart, dateEnd,
				dateStart, dateEnd,
				dateStart, dateEnd,
				dateStart, dateEnd,
				MitraID,
			).Scan(&rekapKurir)
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"data": rekapKurir,
	})
}

func (u *Transaction) ListRekapKurirDailyDetail(c *gin.Context) {
	userID, _ := strconv.Atoi(c.Params.ByName("userId"))
	var data database.User
	u.db.
		Preload("Mitra").
		Where("id = ?", userID).
		Find(&data)
	c.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "data": data})
}

func (u *Transaction) DailyTransactionKurir(c *gin.Context) {
	tz := c.Query("tz")
	if tz == "" {
		tz = "Asia/Jakarta"
	}

	today := carbon.SetTimezone(tz).Now()
	startOfCurrentDay := today.StartOfDay().Carbon2Time()
	endOfCurrentDay := today.EndOfDay().Carbon2Time()

	userID, _ := strconv.Atoi(c.Params.ByName("userId"))
	var orders []database.Order
	database.DBConn.
		Where("user_id = ?", userID).
		Where("assigned_date BETWEEN ? AND ?", startOfCurrentDay, endOfCurrentDay).
		Preload("Province").
		Preload("Village").
		Preload("District").
		Preload("Regency").
		Preload("Mitra").
		Find(&orders)
	c.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "data": orders})

}
