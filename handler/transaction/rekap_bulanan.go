package transaction

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type listRekapBulananItem struct {
	ID     int64  `json:"id"`
	Mitra  string `json:"mitra"`
	Total  int64  `json:"total"`
	Target int64  `json:"target"`
}

func (u *Transaction) ListRekapBulanan(c *gin.Context) {
	rekapBulanan := []listRekapBulananItem{}

	month := c.Query("month")
	year := c.Query("year")
	MitraID := c.Query("mitraID")

	// Get monthly data transaction
	sqlQuery := `
	SELECT
		m.id AS id,
		m.name AS mitra,
		(
			SELECT mt2.target_order
			FROM mitra_targets mt2
			WHERE mt2.mitra_id = m.id
			AND mt2.month = ?
			AND mt2.year = ?
		) AS target,
		(
			SELECT COUNT(*)
			FROM orders AS ord
			WHERE EXTRACT(MONTH FROM ord.process_date) = ?
			AND EXTRACT(YEAR FROM ord.process_date) = ?
			AND ord.mitra_id = m.id
		) AS total
	FROM mitras m
	`

	if MitraID == "all" {
		u.db.Raw(sqlQuery,
			month, year, // For target
			month, year, // For total
		).Scan(&rekapBulanan)
	} else {
		if len(MitraID) > 0 {
			sqlQuery += " WHERE m.id = ?"
			u.db.Raw(sqlQuery,
				month, year, // For target
				month, year, // For total
				MitraID,
			).Scan(&rekapBulanan)
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"data": rekapBulanan,
	})
}
