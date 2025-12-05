package activity

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"xpdisi.id/api/database"
)

type Activity struct {
	db *gorm.DB
}

func NewActivity(db *gorm.DB) *Activity {
	return &Activity{
		db: db,
	}
}

// ListActivity return list of activity
func (u *Activity) ListActivity(c *gin.Context) {
	var activities []database.Activity
	dateStart := c.Query("date-start")
	dateEnd := c.Query("date-end")

	lim := 100
	q := c.Request.URL.Query()
	if max, ok := q["max"]; ok {
		lim, _ = strconv.Atoi(max[0])
	}

	sql := u.db.
		Limit(lim).
		Order("id desc")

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

		sql.Where("created_at BETWEEN ? AND ?", dateStart, dateEnd)
	}

	err := sql.Find(&activities).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "data": activities})
}

// ViewActivity show single Activity
func (u *Activity) ViewActivity(c *gin.Context) {
	activityID, _ := strconv.Atoi(c.Params.ByName("activityId"))
	var data database.Activity
	u.db.Where("id = ?", activityID).Find(&data)
	c.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "data": data})
}
