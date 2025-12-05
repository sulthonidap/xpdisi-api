package stat

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type Stat struct {
	db *gorm.DB
}

func NewStat(db *gorm.DB) *Stat {
	return &Stat{
		db: db,
	}
}

type orderGrowthMonth struct {
	Total int    `json:"total"`
	Month string `json:"month"`
}

type statsResponse struct {
	TotalMitra      int                `json:"totalMitra"`
	TotalCourier    int                `json:"totalCourier"`
	TotalCco        int                `json:"totalCco"`
	TotalOrder      int                `json:"totalOrder"`
	OrderGrowthAvg  int                `json:"orderGrowthAvg"`
	OrderGrowthMax  orderGrowthMonth   `json:"orderGrowthMax"`
	OrderGrowthMin  orderGrowthMonth   `json:"orderGrowthMin"`
	OrderGrowthList []orderGrowthMonth `json:"orderGrowthList"`
}

func (u *Stat) GetStats(c *gin.Context) {
	tzOffset := c.Query("tzOffset")
	if tzOffset == "" {
		tzOffset = "+00:00"
	}

	var result statsResponse

	sqlQuery := `
	SELECT 
		(SELECT COUNT(*) FROM mitras) AS total_mitra,
		(SELECT COUNT(*) FROM users WHERE role = 'kurir') AS total_courier,
		(SELECT COUNT(*) FROM users WHERE role = 'cco') AS total_cco,
		(SELECT COUNT(*) FROM orders) AS total_order,
		(
			SELECT ROUND(AVG(x.total), 0) FROM
			(SELECT COUNT(*) AS total FROM orders GROUP BY DATE_FORMAT(CONVERT_TZ(created_at, '+00:00', ?), '%Y-%m')) x
		) AS order_growth_avg
	`

	u.db.Raw(sqlQuery, tzOffset).Scan(&result)

	sqlQuery = `SELECT COUNT(*) AS total, DATE_FORMAT(CONVERT_TZ(created_at, '+00:00', ?), '%Y-%m') AS month
	FROM orders GROUP BY month
	ORDER BY total DESC LIMIT 1`
	u.db.Raw(sqlQuery, tzOffset).Scan(&result.OrderGrowthMax)

	sqlQuery = `SELECT COUNT(*) AS total, DATE_FORMAT(CONVERT_TZ(created_at, '+00:00', ?), '%Y-%m') AS month
	FROM orders GROUP BY month
	ORDER BY total ASC LIMIT 1`
	u.db.Raw(sqlQuery, tzOffset).Scan(&result.OrderGrowthMin)

	sqlQuery = `SELECT COUNT(*) AS total, DATE_FORMAT(CONVERT_TZ(created_at, '+00:00', ?), '%Y-%m') AS month
	FROM orders GROUP BY month
	ORDER BY month DESC LIMIT 6`
	u.db.Raw(sqlQuery, tzOffset).Scan(&result.OrderGrowthList)

	c.JSON(http.StatusOK, gin.H{
		"data": result,
	})
}
