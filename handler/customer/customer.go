package customer

import (
	"gorm.io/gorm"
)

type Customer struct {
	db *gorm.DB
}

func NewCustomer(db *gorm.DB) *Customer {
	return &Customer{
		db: db,
	}
}
