package database

import (
	"gorm.io/gorm"
)

// Integrator model
type Integrator struct {
	gorm.Model
	Name     string `gorm:"NOT NULL" json:"name"`
	Username string `gorm:"NOT NULL" json:"username"`
	Password string `gorm:"NOT NULL" json:"-" form:"password"`
	Webhook  string `gorm:"NOT NULL" json:"webhook"`
	ExternalAPIURL string `gorm:"NOT NULL" json:"external_api_url"`
	ClientID string `gorm:"NOT NULL" json:"client_id"`
	ClientSecret string `gorm:"NOT NULL" json:"client_secret"`
}
