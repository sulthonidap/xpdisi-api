package order

import (
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type Order struct {
	redis *redis.Client
	db    *gorm.DB
}

func NewOrder(redis *redis.Client, db *gorm.DB) *Order {
	return &Order{
		redis: redis,
		db:    db,
	}
}
