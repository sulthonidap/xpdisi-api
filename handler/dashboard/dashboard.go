package dashboard

import (
	"gorm.io/gorm"
)

type Dashboard struct {
	db *gorm.DB
}

func NewDashboard(db *gorm.DB) *Dashboard {
	return &Dashboard{
		db: db,
	}
}
