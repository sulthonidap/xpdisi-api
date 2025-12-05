package cco

import (
	"gorm.io/gorm"
)

type Cco struct {
	db *gorm.DB
}

func NewCco(db *gorm.DB) *Cco {
	return &Cco{db: db}
}
