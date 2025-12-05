package database

import (
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type Mitra struct {
	gorm.Model
	Name                  string          `gorm:"type:varchar(100)" json:"name"`
	Slug                  string          `gorm:"uniqueIndex:compositeindex;type:varchar(100)" json:"slug"`
	Address               string          `gorm:"type:varchar(200)" json:"address"`
	Phone                 string          `gorm:"type:varchar(20)" json:"phone"`
	IntegratorID          *int            `gorm:"type:int(10) unsigned;index" form:"integratorId" json:"integratorId"`
	ProvinceID            int             `gorm:"type:int(10) unsigned;index" form:"provinceId" json:"provinceId"`
	RegencyID             int             `gorm:"type:int(10) unsigned;index" json:"regencyId"`
	Active                bool            `gorm:"NOT NULL;default:TRUE" json:"active"`
	Logo                  string          `gorm:"type:varchar(200)" form:"logo" json:"logo"`
	Province              Province        `json:"province"`
	Regency               Regency         `json:"regency"`
	Integrator            Integrator      `json:"integrator"`
	HeaderLogo            string          `gorm:"type:varchar(200)" form:"headerLogo" json:"headerLogo"`
	FLabel                string          `gorm:"type:varchar(200)" form:"fLabel" json:"fLabel"`
	Latitude              string          `gorm:"type:varchar(50)" json:"latitude"`
	Longitude             string          `gorm:"type:varchar(50)" json:"longitude"`
	FormType              string          `gorm:"type:varchar(50)" json:"formType"`
	IsNotificationEnabled bool            `gorm:"NOT NULL;default:TRUE" json:"isNotificationEnabled"`
	IsForceClose          bool            `gorm:"NOT NULL;default:FALSE" json:"isForceClose"`
	LabelType             string          `gorm:"type:varchar(50)" json:"labelType"`
	WhatsappID            string          `gorm:"type:varchar(50)" json:"whatsappId"`
	IsTiering             bool            `gorm:"NOT NULL;default:FALSE" json:"isTiering"`
	DistanceMax           float64         `gorm:"type:decimal(8,2)" json:"distanceMax"`
	PresenceDistanceMax   float64         `gorm:"type:decimal(8,2);default:0" json:"presenceDistanceMax"` // Jarak maksimal untuk validasi absen (dalam km)
	PriceMax              decimal.Decimal `gorm:"NOT NULL" sql:"type:decimal(20,8);" json:"priceMax"`
	PriceCourierMax       decimal.Decimal `gorm:"NOT NULL" sql:"type:decimal(20,8);" json:"priceCourierMax"`
	CashMessage           string          `form:"cashMessage" json:"cashMessage"`
	CashlessMessage       string          `form:"cashlessMessage" json:"cashlessMessage"`
	PharmacyMessage       string          `form:"pharmacyMessage" json:"pharmacyMessage"`
	PackagingMessage      string          `form:"packagingMessage" json:"packagingMessage"`
	SendingMessage        string          `form:"sendingMessage" json:"sendingMessage"`
	PendingMessage        string          `form:"pendingMessage" json:"pendingMessage"`
	FinishMessage         string          `form:"finishMessage" json:"finishMessage"`
	WebhookUrl            string          `form:"webhookUrl" json:"webhookUrl"`
	ProfitShare           string          `form:"profitShare" json:"profitShare"`
	IsFare                bool            `gorm:"NOT NULL;default:FALSE" json:"isFare"`
	FareDistanceMin       float64         `gorm:"type:decimal(8,2)" json:"fareDistanceMin"`
	FarePriceMin          decimal.Decimal `gorm:"NOT NULL;default:0" sql:"type:decimal(20,8);" json:"farePriceMin"`
	FareDistancePerKM     float64         `gorm:"type:decimal(8,2)" json:"fareDistancePerKM"`
	FarePricePerKM        decimal.Decimal `gorm:"NOT NULL;default:0" sql:"type:decimal(20,8);" json:"farePricePerKM"`
	APMLink               string          `gorm:"type:varchar(200)" json:"apmLink"`

	// Relasi payroll config
	MitraPayrollConfigs []MitraPayrollConfig `json:"mitraPayrollConfigs"`
}

type MitraProduct struct {
	gorm.Model
	MitraID    int             `gorm:"type:int(10) unsigned;NOT NULL;index" json:"mitraID"`
	ProductID  int             `gorm:"type:int(10) unsigned;NOT NULL;index" json:"productID"`
	Price      decimal.Decimal `gorm:"NOT NULL" json:"price" sql:"type:decimal(20,8);"`
	PriceKurir decimal.Decimal `gorm:"NOT NULL" json:"priceKurir" sql:"type:decimal(20,8);"`

	Mitra   Mitra   `json:"mitra"`
	Product Product `json:"product"`
}

type MitraProvince struct {
	gorm.Model
	MitraID    int `gorm:"type:int(10) unsigned;NOT NULL;index" json:"mitraID"`
	ProvinceID int `gorm:"type:int(10) unsigned;NOT NULL;index" json:"provinceID"`

	Mitra    Mitra    `json:"mitra"`
	Province Province `json:"province"`
}

type MitraRegency struct {
	gorm.Model
	MitraID    int `gorm:"type:int(10) unsigned;NOT NULL;index" json:"mitraID"`
	ProvinceID int `gorm:"type:int(10) unsigned;NOT NULL;index" json:"provinceID"`
	RegencyID  int `gorm:"type:int(10) unsigned;NOT NULL;index" json:"regencyID"`

	Mitra    Mitra    `json:"mitra"`
	Province Province `json:"province"`
	Regency  Regency  `json:"regency"`
}

type MitraDistrict struct {
	gorm.Model
	MitraID    int `gorm:"type:int(10) unsigned;NOT NULL;index" json:"mitraID"`
	RegencyID  int `gorm:"type:int(10) unsigned;NOT NULL;index" json:"regencyID"`
	DistrictID int `gorm:"type:int(10) unsigned;NOT NULL;index" json:"districtID"`

	Mitra    Mitra    `json:"mitra"`
	Regency  Regency  `json:"regency"`
	District District `json:"district"`
}

type MitraVillage struct {
	gorm.Model
	MitraID    int `gorm:"type:int(10) unsigned;NOT NULL;index" json:"mitraID"`
	DistrictID int `gorm:"type:int(10) unsigned;NOT NULL;index" json:"districtID"`
	VillageID  int `gorm:"type:int(10) unsigned;NOT NULL;index" json:"villageID"`

	Mitra    Mitra    `json:"mitra"`
	District District `json:"district"`
	Village  Village  `json:"village"`
}

type MitraSchedule struct {
	gorm.Model
	MitraID   int    `gorm:"type:int(10) unsigned;NOT NULL;index" json:"mitraID"`
	Day       int    `gorm:"type:int(10) unsigned;NOT NULL;index" json:"day"`
	TimeOpen  string `gorm:"type:varchar(10)" json:"timeOpen"`
	TimeClose string `gorm:"type:varchar(10)" json:"timeClose"`
	IsOpen    bool   `gorm:"NOT NULL;default:TRUE" json:"isOpen"`

	Mitra Mitra `json:"mitra"`
}

type MitraTier struct {
	gorm.Model
	Name         string          `gorm:"type:varchar(100)" json:"name"`
	DistanceMin  float64         `gorm:"type:decimal(10,3)" json:"distanceMin"`
	DistanceMax  float64         `gorm:"type:decimal(10,3)" json:"distanceMax"`
	Price        decimal.Decimal `gorm:"NOT NULL" json:"price" sql:"type:decimal(20,8);"`
	PriceCourier decimal.Decimal `gorm:"NOT NULL" json:"priceCourier" sql:"type:decimal(20,8);"`
	MitraID      int             `gorm:"type:int(10) unsigned;NOT NULL;index" json:"mitraID"`

	Mitra Mitra `json:"mitra"`
}

type MitraTarget struct {
	gorm.Model
	MitraID     int `gorm:"type:int(10) unsigned;NOT NULL;index" json:"mitraID"`
	Month       int `gorm:"type:int(10) unsigned;NOT NULL;index" json:"month"`
	Year        int `gorm:"type:int(10) unsigned;NOT NULL;index" json:"year"`
	TargetOrder int `gorm:"type:int(10) unsigned;NOT NULL" json:"targetOrder"`

	Mitra Mitra `json:"mitra"`
}

type MitraFarmasi struct {
	gorm.Model
	MitraID int    `gorm:"type:int(10) unsigned;NOT NULL;index" json:"mitraID"`
	Name    string `gorm:"type:varchar(100)" json:"name"`

	Mitra Mitra `json:"mitra"`
}

type MitraFarmasiPoli struct {
	gorm.Model
	MitraID        int    `gorm:"type:int(10) unsigned;NOT NULL;index" json:"mitraID"`
	MitraFarmasiID int    `gorm:"type:int(10) unsigned;NOT NULL;index" json:"mitraFarmasiID"`
	Name           string `gorm:"type:varchar(100)" json:"name"`

	Mitra        Mitra        `json:"mitra"`
	MitraFarmasi MitraFarmasi `json:"mitraFarmasi"`
}
