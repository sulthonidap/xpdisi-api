package database

import (
	"gorm.io/gorm"
)

type Product struct {
	gorm.Model
	Name string `gorm:"type:varchar(100)" json:"name"`
}
