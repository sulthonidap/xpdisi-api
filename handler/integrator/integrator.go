package integrator

import (
	"gorm.io/gorm"
)

type Integrator struct {
	db *gorm.DB
}

func NewIntegrator(db *gorm.DB) *Integrator {
	return &Integrator{
		db: db,
	}
}
