package database

import (
	"time"

	"gorm.io/gorm"
)

// User model
type Customer struct {
	gorm.Model
	Phone             string     `gorm:"NOT NULL" json:"phone"`
	Password          string     `gorm:"NOT NULL" json:"-" form:"password"`
	Fullname          string     `gorm:"type:varchar(100)" json:"fullname"`
	Address           string     `gorm:"type:text" json:"address"`
	Benchmark         string     `gorm:"type:text" json:"benchmark"`
	RefNo             string     `gorm:"type:varchar(45)" json:"refNo" form:"refNo"`
	ProvinceID        *int       `gorm:"type:varchar(100)" json:"provinceID"`
	RegencyID         *int       `gorm:"type:varchar(100)" json:"regencyID"`
	DistrictID        *int       `gorm:"type:varchar(100)" json:"districtID"`
	VillageID         *int       `gorm:"type:varchar(100)" json:"villageID"`
	LocationAddress   string     `gorm:"type:text" json:"locationAddress"`          // Location Address from Google Maps
	LocationLatitude  string     `gorm:"type:varchar(50)" json:"locationLatitude"`  // Latitude Location Customer
	LocationLongitude string     `gorm:"type:varchar(50)" json:"locationLongitude"` // Longitude Location Customer
	Pin               string     `json:"-"`                                         //Token for forgot password by whatsapp
	ResetDate         *time.Time `json:"-"`
	DefaultAddress    *int       `gorm:"type:int(10) unsigned;index" json:"defaultAddress" form:"defaultAddress"`
	IsLab             bool       `gorm:"NOT NULL;default:FALSE" json:"isLab"`

	Province Province
	Regency  Regency
	District District
	Village  Village
}

type CustomerAddress struct {
	gorm.Model
	CustomerID        int    `gorm:"type:int(10) unsigned;index" json:"customerID" form:"customerId"`
	Address           string `gorm:"type:text" json:"address"`
	ProvinceID        *int   `gorm:"type:varchar(100)" json:"provinceID"`
	RegencyID         *int   `gorm:"type:varchar(100)" json:"regencyID"`
	DistrictID        *int   `gorm:"type:varchar(100)" json:"districtID"`
	VillageID         *int   `gorm:"type:varchar(100)" json:"villageID"`
	Benchmark         string `gorm:"type:text" json:"benchmark"`
	LocationAddress   string `gorm:"type:text" json:"locationAddress"`
	LocationLatitude  string `gorm:"type:varchar(50)" json:"locationLatitude"`
	LocationLongitude string `gorm:"type:varchar(50)" json:"locationLongitude"`
	Category          string `gorm:"type:varchar(100)" json:"category"`
	Default           bool   `gorm:"NOT NULL;default:FALSE" json:"default"`

	Customer Customer
	Province Province
	Regency  Regency
	District District
	Village  Village
}
