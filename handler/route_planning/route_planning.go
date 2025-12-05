package route_planning

import (
	"gorm.io/gorm"
)

type RoutePlanning struct {
	db *gorm.DB
}

func NewRoutePlanning(db *gorm.DB) *RoutePlanning {
	return &RoutePlanning{
		db: db,
	}
}
