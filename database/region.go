package database

import "gorm.io/gorm"

// Region provice province, regency, district model

// Province model
type Province struct {
	gorm.Model
	Name string `gorm:"type:varchar(255)" json:"name"`
}

// Regency model
type Regency struct {
	gorm.Model
	ProvinceID int    `gorm:"type:int(10) unsigned;NOT NULL;index" json:"provinceId"`
	Name       string `gorm:"type:varchar(255)" json:"name"`

	Province Province `json:"province"`
}

// District model
type District struct {
	gorm.Model
	RegencyID int    `gorm:"type:int(10) unsigned;NOT NULL;index" json:"regencyId"`
	Name      string `gorm:"type:varchar(255)" json:"name"`

	Regency Regency `json:"regency"`
}

// Village model
type Village struct {
	gorm.Model
	DistrictID int    `gorm:"type:int(10) unsigned;NOT NULL;index" json:"districtId"`
	Name       string `gorm:"type:varchar(255)" json:"name"`

	District District `json:"district"`
}
