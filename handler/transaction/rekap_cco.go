package transaction

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type listRekapCcoItem struct {
	ID        int64  `json:"id"`
	Fullname  string `json:"fullname"`
	Mitra     string `json:"mitra"`
	Total     int64  `json:"total"`
	Absent    int64  `json:"absent"`
	Assigned  int64  `json:"assigned"`
	Delivered int64  `json:"delivered"`
}

func (u *Transaction) ListRekapCco(c *gin.Context) {
	rekapKurir := []listRekapCcoItem{}

	dateStart := c.Query("dateStart")
	dateEnd := c.Query("dateEnd")
	MitraID := c.Query("mitraID")

	sqlQuery := `
	SELECT
		u.id, 
		u.fullname,
		m.name AS mitra,
		(
			SELECT COUNT(*) 
			FROM orders AS ord
			WHERE ord.assigned_by_id = u.id
				AND ord.status = 'assigned'
				AND ord.assigned_date BETWEEN ? AND ?
		) AS assigned,
		(
			SELECT COUNT(*)
			FROM orders AS ord
			WHERE ord.assigned_by_id = u.id
				AND ord.status = 'delivered'
				AND ord.finish_date BETWEEN ? AND ?
		) AS delivered,
		(
			SELECT COUNT(*)
			FROM orders AS ord
			WHERE ord.assigned_by_id = u.id
				AND ord.status = 'returned'
				AND ord.finish_date BETWEEN ? AND ?
		) AS returned,
		(
			SELECT COUNT(DISTINCT DATE(ord.assigned_date))
			FROM orders AS ord
			WHERE ord.assigned_by_id = u.id
				AND ord.status = 'assigned'
				AND ord.assigned_date BETWEEN ? AND ?
		) AS absent,
		(
			SELECT COUNT(*)
			FROM orders AS ord
			WHERE ord.assigned_by_id = u.id
				AND (ord.status = 'delivered' OR ord.status = 'returned')
				AND ord.finish_date BETWEEN ? AND ?
		) AS total
	FROM users AS u
	LEFT JOIN mitras AS m ON m.id = u.mitra_id
	WHERE u.role = 'cco'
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
