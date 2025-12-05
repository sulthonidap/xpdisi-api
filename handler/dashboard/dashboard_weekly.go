package dashboard

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-module/carbon/v2"
	"gorm.io/gorm"
)

func (u *Dashboard) DashboardWeekly(c *gin.Context) {
	tz := c.Query("tz")
	if tz == "" {
		tz = "Asia/Jakarta"
	}

	today := carbon.SetTimezone(tz).Now()

	// Get the beginning of day of client's timezone in UTC
	// Must be RFC3339 format, e.g. 2022-01-12T17:00:00Z
	todayStartStr := c.Query("todayStart")
	if todayStartStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "todayStart must be provided"})
		return
	}

	// Parse string to time object
	todayStart := today.StartOfDay().ToStdTime()

	// Get the end of day
	todayEnd := todayStart.Add(time.Hour*23 + time.Minute*59 + time.Second*59)

	var latestOrders []orderDailyData

	latestOrders = u.getLatestOrders(todayStart, todayEnd)
	c.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "data": latestOrders})

}

func (u *Dashboard) getLatestOrders(todayStart time.Time, todayEnd time.Time) []orderDailyData {
	result := []orderDailyData{}
	tmpResult := []orderDailyData{}

	sqlQuery := ""

	sqlQuery = getSQLOrderByDate(todayStart.Add(time.Hour*-24*6), todayEnd.Add(time.Hour*-24*6))
	u.db.Session(&gorm.Session{}).Raw(sqlQuery).Scan(&tmpResult)
	result = append(result, tmpResult[0])

	sqlQuery = getSQLOrderByDate(todayStart.Add(time.Hour*-24*5), todayEnd.Add(time.Hour*-24*5))
	u.db.Session(&gorm.Session{}).Raw(sqlQuery).Scan(&tmpResult)
	result = append(result, tmpResult[0])

	sqlQuery = getSQLOrderByDate(todayStart.Add(time.Hour*-24*4), todayEnd.Add(time.Hour*-24*4))
	u.db.Session(&gorm.Session{}).Raw(sqlQuery).Scan(&tmpResult)
	result = append(result, tmpResult[0])

	sqlQuery = getSQLOrderByDate(todayStart.Add(time.Hour*-24*3), todayEnd.Add(time.Hour*-24*3))
	u.db.Session(&gorm.Session{}).Raw(sqlQuery).Scan(&tmpResult)
	result = append(result, tmpResult[0])

	sqlQuery = getSQLOrderByDate(todayStart.Add(time.Hour*-24*2), todayEnd.Add(time.Hour*-24*2))
	u.db.Session(&gorm.Session{}).Raw(sqlQuery).Scan(&tmpResult)
	result = append(result, tmpResult[0])

	sqlQuery = getSQLOrderByDate(todayStart.Add(time.Hour*-24*1), todayEnd.Add(time.Hour*-24*1))
	u.db.Session(&gorm.Session{}).Raw(sqlQuery).Scan(&tmpResult)
	result = append(result, tmpResult[0])

	sqlQuery = getSQLOrderByDate(todayStart, todayEnd)
	u.db.Session(&gorm.Session{}).Raw(sqlQuery).Scan(&tmpResult)
	result = append(result, tmpResult[0])

	return result
}

func getSQLOrderByDate(dateStart time.Time, dateEnd time.Time) string {
	sqlDateStart := dateStart.Format("2006-01-02 15:04:05")
	sqlDateEnd := dateEnd.Format("2006-01-02 15:04:05")

	sqlQuery := `SELECT
    '` + dateStart.Format(time.RFC3339) + `' AS date_start,
    '` + dateEnd.Format(time.RFC3339) + `' AS date_end,
    (SELECT COUNT(1) FROM orders WHERE (orders.created_at BETWEEN '` +
		sqlDateStart + `' AND '` + sqlDateEnd + `')) AS total`

	return sqlQuery
}
