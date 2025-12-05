package mitra

import (
	"net/http"
	"time"

	log "xpdisi.id/api/log"

	jwt "github.com/appleboy/gin-jwt/v2"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
	"xpdisi.id/api/database"
)

// Mitra form
type mitraForm struct {
	ID                string           `form:"id" json:"id"`
	Name              string           `form:"name" json:"name"`
	Slug              string           `form:"slug" json:"slug"`
	Address           string           `form:"address" json:"address"`
	Phone             string           `form:"phone" json:"phone"`
	Province          *int             `form:"province" json:"province"`
	Regency           *int             `form:"regency" json:"regency"`
	Integrator        *int             `form:"integrator" json:"integrator,omitempty"`
	Logo              string           `form:"logo" json:"logo"`
	HeaderLogo        string           `form:"headerLogo" json:"headerLogo"`
	FLabel            string           `form:"fLabel" json:"fLabel"`
	Latitude          string           `form:"latitude" json:"latitude"`
	Longitude         string           `form:"longitude" json:"longitude"`
	FormType          string           `form:"formType" json:"formType"`
	LabelType         string           `form:"labelType" json:"labelType"`
	WhatsappID        string           `form:"whatsappId" json:"whatsappId"`
	CashMessage       string           `form:"cashMessage" json:"cashMessage"`
	CashlessMessage   string           `form:"cashlessMessage" json:"cashlessMessage"`
	PharmacyMessage   string           `form:"pharmacyMessage" json:"pharmacyMessage"`
	PackagingMessage  string           `form:"packagingMessage" json:"packagingMessage"`
	SendingMessage    string           `form:"sendingMessage" json:"sendingMessage"`
	PendingMessage    string           `form:"pendingMessage" json:"pendingMessage"`
	FinishMessage     string           `form:"finishMessage" json:"finishMessage"`
	DistanceMax       *decimal.Decimal `form:"distanceMax" json:"distanceMax"`
	PriceMax          *int             `form:"priceMax" json:"priceMax"`
	PriceCourierMax   *int             `form:"priceCourierMax" json:"priceCourierMax"`
	WebhookUrl        string           `form:"webhookUrl" json:"webhookUrl"`
	ProfitShare       string           `form:"profitShare" json:"profitShare"`
	FareDistanceMin   *int             `form:"fareDistanceMin" json:"fareDistanceMin"`
	FarePriceMin      *int             `form:"farePriceMin" json:"farePriceMin"`
	FareDistancePerKM *int             `form:"fareDistancePerKM" json:"fareDistancePerKM"`
	FarePricePerKM    *int             `form:"farePricePerKM" json:"farePricePerKM"`
	APMLink           string           `form:"apmLink" json:"apmLink"`
	PresenceDistanceMax *float64 `form:"presenceDistanceMax" json:"presenceDistanceMax"`
}

type Mitra struct {
	redis *redis.Client
	db    *gorm.DB
}

func NewMitra(redis *redis.Client, db *gorm.DB) *Mitra {
	return &Mitra{
		redis: redis,
		db:    db,
	}
}

// AddMitra add a user
func (m *Mitra) AddMitra(c *gin.Context) {
	var form mitraForm
	if err := c.ShouldBind(&form); err != nil {
		log.Error(err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Only admin are allowed
	claims := jwt.ExtractClaims(c)
	if claims["role"] == "admin" {

		// Check operation
		var err error
		var ops string
		if form.ID != "" && form.ID != "0" {
			// Edit mode
			ops = "Update a mitra data: " + form.ID
			var mitra database.Mitra
			m.db.Where("id = ?", form.ID).Find(&mitra)

			updateData := make(map[string]interface{})
			if form.Name != "" {
				updateData["Name"] = form.Name
			}
			if form.Slug != "" {
				updateData["Slug"] = form.Slug
			}
			if form.Phone != "" {
				updateData["Phone"] = form.Phone
			}
			if form.Address != "" {
				updateData["Address"] = form.Address
			}
			if form.HeaderLogo != "" {
				updateData["HeaderLogo"] = form.HeaderLogo
			}
			if form.FLabel != "" {
				updateData["FLabel"] = form.FLabel
			}
			if form.Logo != "" {
				updateData["Logo"] = form.Logo
			}
			if form.Latitude != "" {
				updateData["Latitude"] = form.Latitude
			}
			if form.Longitude != "" {
				updateData["Longitude"] = form.Longitude
			}
			if form.WhatsappID != "" {
				updateData["WhatsappID"] = form.WhatsappID
			}
			if form.FormType != "" {
				updateData["FormType"] = form.FormType
			}
			if form.LabelType != "" {
				updateData["LabelType"] = form.LabelType
			}
			if form.Province != nil {
				updateData["ProvinceID"] = form.Province
			}
			if form.Regency != nil {
				updateData["RegencyID"] = form.Regency
			}
			if form.Integrator != nil {
				updateData["IntegratorID"] = form.Integrator
			}
			if form.CashMessage != "" {
				updateData["CashMessage"] = form.CashMessage
			}
			if form.CashlessMessage != "" {
				updateData["CashlessMessage"] = form.CashlessMessage
			}
			if form.PharmacyMessage != "" {
				updateData["PharmacyMessage"] = form.PharmacyMessage
			}
			if form.PackagingMessage != "" {
				updateData["PackagingMessage"] = form.PackagingMessage
			}
			if form.SendingMessage != "" {
				updateData["SendingMessage"] = form.SendingMessage
			}
			if form.PendingMessage != "" {
				updateData["PendingMessage"] = form.PendingMessage
			}
			if form.FinishMessage != "" {
				updateData["FinishMessage"] = form.FinishMessage
			}
			if form.DistanceMax != nil {
				updateData["DistanceMax"] = form.DistanceMax
			}
			if form.PriceMax != nil {
				updateData["PriceMax"] = *form.PriceMax
			}
			if form.PriceCourierMax != nil {
				updateData["PriceCourierMax"] = *form.PriceCourierMax
			}
			if form.WebhookUrl != "" {
				updateData["WebhookUrl"] = form.WebhookUrl
			}
			if form.ProfitShare != "" {
				updateData["ProfitShare"] = form.ProfitShare
			}
			if form.FareDistanceMin != nil {
				updateData["FareDistanceMin"] = form.FareDistanceMin
			}
			if form.FarePriceMin != nil {
				updateData["FarePriceMin"] = form.FarePriceMin
			}
			if form.FareDistancePerKM != nil {
				updateData["FareDistancePerKM"] = form.FareDistancePerKM
			}
			if form.FarePricePerKM != nil {
				updateData["FarePricePerKM"] = form.FarePricePerKM
			}
			if form.APMLink != "" {
				updateData["APMLink"] = form.APMLink
			}
			if form.PresenceDistanceMax != nil {
				updateData["PresenceDistanceMax"] = form.PresenceDistanceMax
			}
			err = m.db.Model(&mitra).Updates(&updateData).Error
		} else {
			// Insert mode
			ops = "Add a new mitra"

			priceMaxDes := decimal.NewFromInt(0)
			priceCourierMaxDes := decimal.NewFromInt(0)
			// convert *int to Decimal
			if form.PriceMax != nil {
				priceMaxDes = decimal.NewFromInt(int64(*form.PriceMax))
			}
			if form.PriceCourierMax != nil {
				priceCourierMaxDes = decimal.NewFromInt(int64(*form.PriceCourierMax))
			}

			distanceMax := float64(0)
			if form.DistanceMax != nil {
				distanceMax = form.DistanceMax.InexactFloat64()
			}

			err = m.db.Create(&database.Mitra{
				Name:              form.Name,
				Slug:              form.Slug,
				Address:           form.Address,
				Phone:             form.Phone,
				ProvinceID:        *form.Province,
				Logo:              form.Logo,
				FLabel:            form.FLabel,
				HeaderLogo:        form.HeaderLogo,
				RegencyID:         *form.Regency,
				IntegratorID:      form.Integrator,
				DistanceMax:       distanceMax,
				PriceMax:          priceMaxDes,
				PriceCourierMax:   priceCourierMaxDes,
				ProfitShare:       form.ProfitShare,
				FareDistanceMin:   float64(*form.FareDistanceMin),
				FarePriceMin:      decimal.NewFromInt(int64(*form.FarePriceMin)),
				FareDistancePerKM: float64(*form.FareDistancePerKM),
				FarePricePerKM:    decimal.NewFromInt(int64(*form.FarePricePerKM)),
				APMLink:           form.APMLink,
				PresenceDistanceMax: *form.PresenceDistanceMax,
			}).Error
		}

		if err != nil {
			log.Error(err)
			c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
			return
		}

		// Activity log
		database.AddActivity(
			claims["username"].(string),
			ops,
			c,
		)

		c.JSON(http.StatusOK, gin.H{
			"status":  http.StatusOK,
			"message": ops})

	} else {
		log.Error("Bad request")
		c.JSON(http.StatusOK, gin.H{"status": http.StatusBadRequest,
			"message": "Bad request"})
	}
}

type listMitra struct {
	ID         int64
	Name       string `json:"name"`
	Slug       string `json:"slug"`
	Address    string `json:"address"`
	Phone      string `json:"phone"`
	Active     bool   `json:"active"`
	Logo       string `json:"logo"`
	FormType   string `json:"formType"`
	Integrator string `json:"integrator"`
	LabelType  string `json:"labelType"`
	Latitude   string `json:"latitude"`
	Longitude  string `json:"longitude"`
}

func (m *Mitra) ListMitra(c *gin.Context) {
	var mitras []listMitra
	province := c.Query("province")
	integrator := c.Query("integrator")

	sql := m.db.Table("mitras AS m")
	if province != "" {
		sql = sql.Where("m.province_id = ?", province)
	}
	if integrator != "" {
		sql = sql.Where("m.integrator_id = ?", integrator)
	}

	err := sql.Select("m.id, m.name, m.address, m.slug, m.phone, m.active, m.logo, m.form_type, m.label_type, i.name as integrator, m.latitude, m.longitude").
		Joins("LEFT JOIN integrators i ON i.id = m.integrator_id").
		Order("m.id desc").
		Find(&mitras).Error

	if err != nil {
		log.Error(err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "data": mitras})
}

func (m *Mitra) ViewMitra(c *gin.Context) {
	mitraID := c.Param("mitraId")
	var data database.Mitra
	err := m.db.
		Preload("Province").
		Preload("Integrator").
		Where("id = ?", mitraID).Find(&data).Error
	if err != nil {
		log.Error(err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "data": data})
}

type DetailMitra struct {
	ID              int64
	Address         string  `json:"address"`
	FormType        string  `json:"formType"`
	HeaderLogo      string  `json:"headerLogo"`
	Logo            string  `json:"logo"`
	Name            string  `json:"name"`
	Phone           string  `json:"phone"`
	ProvinceId      int     `json:"provinceId"`
	IntegratorId    int64   `json:"integratorId"`
	Slug            string  `json:"slug"`
	IsOpen          bool    `json:"isOpen"`
	IsForceClose    bool    `json:"isForceClose"`
	TimeOpen        string  `json:"timeOpen"`
	TimeClose       string  `json:"timeClose"`
	WhatsappID      string  `json:"whatsappId"`
	Latitude        string  `json:"latitude"`
	Longitude       string  `json:"longitude"`
	IsTiering       bool    `json:"isTiering"`
	DistanceMax     float64 `json:"distanceMax"`
	PriceMax        int     `json:"priceMax"`
	PriceCourierMax int     `json:"priceCourierMax"`
	IsFare          bool    `json:"isFare"`
	APMLink         string  `json:"apmLink"`
	PresenceDistanceMax float64 `json:"presenceDistanceMax"`

	Province   database.Province
	Integrator database.Integrator
}

func (m *Mitra) DetailMitraAPM(c *gin.Context) {
	mitraSlug := c.Param("mitraSlug")
	var data struct {
		APMLink string `json:"apmLink"`
	}

	err := m.db.Table("mitras").
		Select("apm_link").
		Where("slug = ?", mitraSlug).
		First(&data).Error

	if err != nil {
		log.Error(err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	response := gin.H{
		"status": http.StatusOK,
		"result": data,
	}

	if data.APMLink == "" {
		response["message"] = "APM link has not been set"
	}

	c.JSON(http.StatusOK, response)
}

func (m *Mitra) UpdateMitraAPM(c *gin.Context) {
	mitraSlug := c.Param("mitraSlug")

	var form struct {
		APMLink string `json:"apmLink" binding:"required"`
	}

	if err := c.ShouldBindJSON(&form); err != nil {
		log.Error(err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result := m.db.Table("mitras").
		Where("slug = ?", mitraSlug).
		Update("apm_link", form.APMLink)

	if result.Error != nil {
		log.Error(result.Error)
		c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
		return
	}

	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{
			"status":  http.StatusNotFound,
			"message": "Mitra not found",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  http.StatusOK,
		"message": "APM Link updated successfully",
	})
}

func (m *Mitra) DetailMitra(c *gin.Context) {
	mitraSlug := c.Param("mitraSlug")
	var data DetailMitra
	err := m.db.Table("mitras").
		Preload("Province").
		Preload("Integrator").
		Where("slug = ?", mitraSlug).Find(&data).Error
	if err != nil {
		log.Error(err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	isOpen, timeOpen, timeClose := m.CheckCurrentTimeOpenStatus(data.ID, c)

	data.IsOpen = isOpen
	data.TimeOpen = timeOpen
	data.TimeClose = timeClose
	c.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "data": data})
}

func (m *Mitra) CheckCurrentTimeOpenStatus(mitraID int64, c *gin.Context) (bool, string, string) {
	var schedule database.MitraSchedule

	currentTime := time.Now()

	// Initiate timezone to utc+7
	loc, _ := time.LoadLocation("Asia/Bangkok")
	utc7Time := currentTime.In(loc)
	timeNow := utc7Time.Format("15:04:05")
	dayOfWeek := int(currentTime.Weekday())

	result := m.db.Where("mitra_id = ? AND day = ?",
		mitraID, dayOfWeek).First(&schedule)

	if result.Error != nil {
		log.Error(result.Error)
		return false, "", ""
	}

	if result.RowsAffected > 0 {
		if schedule.TimeOpen <= timeNow && timeNow <= schedule.TimeClose && schedule.IsOpen {
			return true, schedule.TimeOpen, schedule.TimeClose
		}
	}

	return false, schedule.TimeOpen, schedule.TimeClose
}
