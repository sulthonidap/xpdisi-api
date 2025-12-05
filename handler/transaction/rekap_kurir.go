package transaction

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type listRekapKurirItem struct {
	ID        int64  `json:"id"`
	Fullname  string `json:"fullname"`
	Mitra     string `json:"mitra"`
	Assigned  int64  `json:"assigned"`
	Pickup    int64  `json:"pickup"`
	Delivered int64  `json:"delivered"`
	Returned  int64  `json:"returned"`
	Absent    int64  `json:"absent"`
	Onduty    int64  `json:"onduty"`
}

func (u *Transaction) ListRekapKurir(c *gin.Context) {
	rekapKurir := []listRekapKurirItem{}

	dateStart := c.Query("dateStart")
	dateEnd := c.Query("dateEnd")
	MitraID := c.Query("mitraID")

	// Get data transaction by kurir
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
			SELECT COUNT(DISTINCT DATE(ord.assigned_date))
			FROM orders AS ord
			WHERE ord.user_id = u.id
				AND ord.assigned_date BETWEEN ? AND ?
		) AS onduty,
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
				dateStart, dateEnd,
				MitraID,
			).Scan(&rekapKurir)
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"data": rekapKurir,
	})
}
