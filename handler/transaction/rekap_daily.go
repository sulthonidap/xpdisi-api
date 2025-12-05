package transaction

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type listRekapDailyItem struct {
	ID         int64  `json:"id"`
	Name       string `json:"name"`
	Mitra      string `json:"mitra"`
	Total      int64  `json:"total"`
	Delivered  int64  `json:"delivered"`
	Process    int64  `json:"process"`
	Pickup     int64  `json:"pickup"`
	Assigned   int64  `json:"assigned"`
	Preprocess int64  `json:"preprocess"`
	Target     int64  `json:"target"`
}

func (u *Transaction) ListRekapDaily(c *gin.Context) {
	rekapDaily := []listRekapDailyItem{}

	dateStart := c.Query("dateStart")
	dateEnd := c.Query("dateEnd")
	MitraID := c.Query("mitraID")

	// Get monthly data transaction
	sqlQuery := `
	SELECT
		m.id AS id,
		m.name AS name,
		m.name AS mitra,
		(
			SELECT mt2.target_order
			FROM mitra_targets mt2
			WHERE mt2.mitra_id = m.id
			AND mt2.month = EXTRACT(MONTH FROM DATE(?)) 
			AND mt2.year = EXTRACT(YEAR FROM DATE(?))
		) AS target,
		(
			SELECT COUNT(*)
			FROM orders AS ord
			WHERE ord.created_at BETWEEN ? AND ?
			AND ord.mitra_id = m.id
		) AS total,
		(
			SELECT COUNT(*)
			FROM orders AS ord
			WHERE ord.created_at BETWEEN ? AND ?
			AND ord.mitra_id = m.id
			AND ord.status = 'delivered'
		) AS delivered,
		(
			SELECT COUNT(*)
			FROM orders AS ord
			WHERE ord.created_at BETWEEN ? AND ?
			AND ord.mitra_id = m.id
			AND ord.status = 'process'
		) AS process,
		(
			SELECT COUNT(*)
			FROM orders AS ord
			WHERE ord.created_at BETWEEN ? AND ?
			AND ord.mitra_id = m.id
			AND ord.status = 'pickup'
		) AS pickup,
		(
			SELECT COUNT(*)
			FROM orders AS ord
			WHERE ord.created_at BETWEEN ? AND ?
			AND ord.mitra_id = m.id
			AND ord.status = 'assigned'
		) AS assigned,
		(
			SELECT COUNT(*)
			FROM orders AS ord
			WHERE ord.created_at BETWEEN ? AND ?
			AND ord.mitra_id = m.id
			AND ord.status = 'preprocess'
		) AS preprocess
	FROM mitras m
	`

	if MitraID == "all" {
		u.db.Raw(sqlQuery,
			dateStart, dateStart, // For target
			dateStart, dateEnd, // For total
			dateStart, dateEnd, // For delivered
			dateStart, dateEnd, // For process
			dateStart, dateEnd, // For pickup
			dateStart, dateEnd, // For assigned
			dateStart, dateEnd, // For preprocess
		).Scan(&rekapDaily)
	} else {
		if len(MitraID) > 0 {
			sqlQuery += " WHERE m.id = ?"
			u.db.Raw(sqlQuery,
				dateStart, dateStart, // For target
				dateStart, dateEnd, // For total
				dateStart, dateEnd, // For delivered
				dateStart, dateEnd, // For process
				dateStart, dateEnd, // For pickup
				dateStart, dateEnd, // For assigned
				dateStart, dateEnd, // For preprocess
				MitraID,
			).Scan(&rekapDaily)
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"data": rekapDaily,
	})
}
