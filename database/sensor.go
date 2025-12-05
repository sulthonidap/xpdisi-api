package database

import (
	"time"

	"gorm.io/gorm"
)

// SensorData represents simple sensor readings from IoT devices
type SensorData struct {
	gorm.Model
	ID          uint      `json:"id" gorm:"primaryKey"`
	DeviceID    string    `json:"device_id" gorm:"size:50;not null;index"`
	Temperature float64   `json:"temperature" gorm:"type:decimal(5,2);not null"`
	Humidity    float64   `json:"humidity" gorm:"type:decimal(5,2);not null"`
	Timestamp   time.Time `json:"timestamp" gorm:"not null;index"`
}
