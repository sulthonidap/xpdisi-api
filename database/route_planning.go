package database

import (
	"time"

	"gorm.io/gorm"
)

// RoutePlan menyimpan rencana rute kurir untuk hari tertentu
type RoutePlan struct {
	gorm.Model
	CourierID       int       `gorm:"type:int(10) unsigned;index" json:"courierID"`
	PlanDate        time.Time `gorm:"type:date;index" json:"planDate"`                // Tanggal rencana rute
	Status          string    `gorm:"type:varchar(20);default:planned" json:"status"` // planned, active, completed
	TotalOrders     int       `gorm:"type:int(10)" json:"totalOrders"`
	CompletedOrders int       `gorm:"type:int(10);default:0" json:"completedOrders"`
	CreatedAt       time.Time `gorm:"type:datetime" json:"createdAt"`
	UpdatedAt       time.Time `gorm:"type:datetime" json:"updatedAt"`

	// Relations
	Courier User            `gorm:"foreignKey:CourierID"`
	Items   []RoutePlanItem `gorm:"foreignKey:RoutePlanID"`
}

// RoutePlanItem menyimpan detail item dalam rencana rute
type RoutePlanItem struct {
	gorm.Model
	RoutePlanID   int        `gorm:"type:int(10) unsigned;index" json:"routePlanID"`
	OrderID       int        `gorm:"type:int(10) unsigned;index" json:"orderID"`
	SequenceOrder int        `gorm:"type:int(10)" json:"sequenceOrder"`              // Urutan dalam rute (1, 2, 3, dst)
	Status        string     `gorm:"type:varchar(20);default:planned" json:"status"` // planned, pickup, delivered, returned
	EstimatedTime *time.Time `gorm:"type:datetime" json:"estimatedTime"`             // Estimasi waktu tiba
	ActualTime    *time.Time `gorm:"type:datetime" json:"actualTime"`                // Waktu aktual tiba
	Notes         string     `gorm:"type:text" json:"notes"`                         // Catatan kurir
	CreatedAt     time.Time  `gorm:"type:datetime" json:"createdAt"`
	UpdatedAt     time.Time  `gorm:"type:datetime" json:"updatedAt"`

	// Relations
	RoutePlan RoutePlan `gorm:"foreignKey:RoutePlanID"`
	Order     Order     `gorm:"foreignKey:OrderID"`
}

// RouteProgress menyimpan tracking progress pengiriman
type RouteProgress struct {
	gorm.Model
	RoutePlanItemID int       `gorm:"type:int(10) unsigned;index" json:"routePlanItemID"`
	Status          string    `gorm:"type:varchar(20)" json:"status"` // on_route, arrived, completed
	Latitude        string    `gorm:"type:varchar(50)" json:"latitude"`
	Longitude       string    `gorm:"type:varchar(50)" json:"longitude"`
	Address         string    `gorm:"type:text" json:"address"`
	Timestamp       time.Time `gorm:"type:datetime" json:"timestamp"`
	Notes           string    `gorm:"type:text" json:"notes"`

	// Relations
	RoutePlanItem RoutePlanItem `gorm:"foreignKey:RoutePlanItemID"`
}
