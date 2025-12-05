package transaction

import (
	"net/http"
	"strconv"
	"time"

	jwt "github.com/appleboy/gin-jwt/v2"
	"github.com/gin-gonic/gin"
)

type MapTransactionListItem struct {
	ID                uint
	RefNo             string
	Status            string
	CreatedAt         time.Time
	Mitra             string
	Recipient         string
	Address           string
	Courier           *string
	Regency           string
	Village           string
	District          string
	Latitude          string
	Longitude         string
	Payment           string
	Resi              string
	Feedback          bool
	LocationAddress   string
	LocationLatitude  string
	LocationLongitude string
}

func (u *Transaction) MapTransactionList(c *gin.Context) {
	search := c.Query("search")
	mitraId := c.Query("mitraId")
	userId := c.Query("userId")
	status := c.QueryArray("status")
	dateStart := c.Query("dateStart")
	dateEnd := c.Query("dateEnd")
	payment := c.Query("payment")
	lastId, _ := strconv.Atoi(c.Query("lastId"))
	page, _ := strconv.Atoi(c.Query("page"))
	resi := c.Query("resi")

	claims := jwt.ExtractClaims(c)
	role := claims["role"]
	mitraID := int(claims["mitraID"].(float64))

	if page == 0 {
		page = 1
	}

	if mitraId == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "mitraId must be provided"})
		return
	}

	// Get list data order
	list := []MapTransactionListItem{}
	sql := u.db.
		Table("orders ord").
		Joins("left join mitras m on m.id = ord.mitra_id").
		Joins("left join users u on u.id = ord.user_id").
		Joins("left join regencies r on r.id = ord.regency_id").
		Joins("left join districts p on p.id = ord.district_id").
		Joins("left join villages v on v.id = ord.village_id").
		Select("ord.id, ord.ref_no, ord.status, ord.feedback, ord.payment, ord.created_at, ord.resi, ord.location_address as location_address , ord.location_latitude as location_latitude, ord.location_longitude as location_longitude, m.name mitra, ord.name recipient, r.name regency, p.name district, v.name village, ord.address, u.fullname courier").
		// long tempat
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
		sql = sql.Where("ord.name LIKE ? OR ord.resi LIKE ?", search+"%", search+"%")
	}

	if userId != "" {
		sql = sql.Where("ord.user_id = ?", userId)
	}

	if resi != "" {
		var totalDoc int64
		u.db.Table("orders").
			Where("ord.resi = ?", resi).
			Count(&totalDoc)
		if totalDoc > 0 {
			sql.Where("ord.resi = ?", resi)
		} else {
			digitId := resi[6:]
			sql.Where("d.id = ?", digitId)
		}

	}

	if payment != "all" {
		if payment == "Tunai" {
			sql = sql.Where("ord.payment = 'Tunai'")
		}
		if payment == "Non-tunai" {
			sql = sql.Where("ord.payment = 'Non-tunai'")
		}
	}

	if len(status) > 0 {
		sql = sql.Where("ord.status IN ?", status)
	}

	if role == "mitra" && mitraID != 0 {
		sql = sql.Where("ord.mitra_id = ?", mitraID)
	}

	if role == "cco" && mitraID != 0 {
		sql = sql.Where("ord.mitra_id = ?", mitraID)
	}

	var total int64
	sql2 := sql
	if err := sql2.Count(&total).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	err := sql.
		Where("ord.id > ?", lastId).
		Order("ord.id ASC").
		Scan(&list).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":  list,
		"total": total,
	})
}
