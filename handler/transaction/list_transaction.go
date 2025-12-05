package transaction

import (
	"net/http"
	"strconv"
	"time"

	jwt "github.com/appleboy/gin-jwt/v2"
	"github.com/gin-gonic/gin"
)

type transactionListItem struct {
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
	ProductPrice      int
	Price             string
	Tier              string
	ProfitShare       string
	Distance          string
	Patient           string
	PriceCourierTier  string
}

func (u *Transaction) TransactionList(c *gin.Context) {
	search := c.Query("search")
	mitraId := c.Query("mitraId")
	userId := c.Query("userId")
	status := c.QueryArray("status")
	dateStart := c.Query("dateStart")
	dateEnd := c.Query("dateEnd")
	payment := c.Query("payment")
	lastId, _ := strconv.Atoi(c.Query("lastId"))
	page, _ := strconv.Atoi(c.Query("page"))
	perPage, _ := strconv.Atoi(c.Query("perPage"))
	resi := c.Query("resi")

	claims := jwt.ExtractClaims(c)
	role := claims["role"]
	mitraID := int(claims["mitraID"].(float64))

	// Pagination method
	if page == 0 {
		page = 1
	}

	if perPage == 0 {
		perPage = 10
	}

	if perPage > 1000 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "perPage limit exceeded"})
		return
	}

	if mitraId == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "mitraId must be provided"})
		return
	}

	// Get list data order
	list := []transactionListItem{}
	sql := u.db.
		Table("orders ord").
		Joins("left join mitras m on m.id = ord.mitra_id").
		Joins("left join users u on u.id = ord.user_id").
		Joins("left join regencies r on r.id = ord.regency_id").
		Joins("left join districts p on p.id = ord.district_id").
		Joins("left join villages v on v.id = ord.village_id").
		Joins("left join mitra_tiers mt on mt.id = ord.mitra_tier_id").
		Select("mt.name as tier,mt.price_courier as price_courier_tier, ord.distance,ord.product_price, ord.id, ord.ref_no, ord.status, ord.feedback, ord.payment, ord.created_at, ord.resi, ord.patient , ord.location_address as location_address , ord.location_latitude as location_latitude, ord.location_longitude as location_longitude, m.name mitra, ord.name recipient, r.name regency, p.name district, v.name village, ord.address, u.fullname courier, m.profit_share").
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
		Limit(perPage).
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
