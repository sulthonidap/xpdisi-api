package database

import (
	"time"

	"gorm.io/gorm"
)

type Presence struct {
	gorm.Model
	TimeStart          *time.Time `gorm:"type:datetime" json:"timestart"`
	TimeStartPhoto     string     `gorm:"type:varchar(100)" json:"timestartphoto"`
	TimeStartLatitude  string     `gorm:"type:varchar(50)" json:"timestartlatitude"`
	TimeStartLongitude string     `gorm:"type:varchar(50)" json:"timestartlongitude"`
	TimeStartLocation  string     `gorm:"type:text" json:"timestartlocation"`
	TimeEnd            *time.Time `gorm:"type:datetime" json:"timeend"`
	TimeEndPhoto       string     `gorm:"type:varchar(100)" json:"timeendphoto"`
	TimeEndLatitude    string     `gorm:"type:varchar(50)" json:"timeendlatitude"`
	TimeEndLongitude   string     `gorm:"type:varchar(50)" json:"timeendlongitude"`
	TimeEndLocation    string     `gorm:"type:text" json:"timeendlocation"`
	UserID             int        `gorm:"type:int(10) unsigned;index" json:"userID" form:"userId"`
	IsPresence         bool       `gorm:"NOT NULL;default:FALSE" json:"ispresence"`
	MitraID            int        `gorm:"type:int(10) unsigned;index" json:"mitraID" form:"mitraId"`

	User  User
	Mitra Mitra
}

type CourierPresence struct {
	gorm.Model
	TimeStart          *time.Time `gorm:"type:datetime" json:"timestart"`
	TimeStartPhoto     string     `gorm:"type:varchar(100)" json:"timestartphoto"`
	TimeStartLatitude  string     `gorm:"type:varchar(50)" json:"timestartlatitude"`
	TimeStartLongitude string     `gorm:"type:varchar(50)" json:"timestartlongitude"`
	TimeStartLocation  string     `gorm:"type:text" json:"timestartlocation"`
	TimeEnd            *time.Time `gorm:"type:datetime" json:"timeend"`
	TimeEndPhoto       string     `gorm:"type:varchar(100)" json:"timeendphoto"`
	TimeEndLatitude    string     `gorm:"type:varchar(50)" json:"timeendlatitude"`
	TimeEndLongitude   string     `gorm:"type:varchar(50)" json:"timeendlongitude"`
	TimeEndLocation    string     `gorm:"type:text" json:"timeendlocation"`
	UserID             int        `gorm:"type:int(10) unsigned;index" json:"userID" form:"userId"`
	IsPresence         bool       `gorm:"NOT NULL;default:FALSE" json:"ispresence"`
	MitraID            int        `gorm:"type:int(10) unsigned;index" json:"mitraID" form:"mitraId"`

	User  User
	Mitra Mitra
}

type CourierLocation struct {
	gorm.Model
	UserID      int     `gorm:"type:int(10) unsigned;uniqueIndex" json:"userID" form:"userId"`
	Latitude    float64 `gorm:"type:decimal(8,2)" json:"latitude"`
	Longitude   float64 `gorm:"type:decimal(8,2)" json:"longitude"`
	Description string  `gorm:"type:varchar(255)" json:"description"`

	User User
}
