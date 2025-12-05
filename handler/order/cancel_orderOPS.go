package order

import (
	"fmt"
	"net/http"

	log "xpdisi.id/api/log"

	"github.com/gin-gonic/gin"
	"xpdisi.id/api/database"
)

type cancelOrderOPSform struct {
	ID           string `json:"id" form:"id"`
	Status       string `json:"status" form:"status"`
	UserID       *int   `json:"user_id" form:"user_id"`
	CancelReason string `json:"cancel_reason" form:"cancel_reason"`
	CancelDate   string `json:"cancel_date" form:"cancel_date"`
}

// Feedback update order
func (u *Order) CancelOrderOPS(c *gin.Context) {
	// Prepare order
	var form cancelOrderOPSform
	if err := c.ShouldBind(&form); err != nil {
		log.Error(err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var order database.Order
	database.DBConn.
		Where("id = ?", form.ID).
		First(&order)

	if order.ID == 0 {
		log.Error("User not found")
		c.JSON(http.StatusNotFound, gin.H{"error": fmt.Errorf("order not found")})
		return
	}

	updateData := make(map[string]interface{})
	updateData["status"] = "canceled"
	updateData["cancel_date"] = form.CancelDate
	updateData["cancel_reason"] = form.CancelReason
	updateData["user_id"] = nil

	// Update the order
	err := database.DBConn.Model(&order).Updates(updateData).Error

	if err != nil {
		log.Error(err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "data": order})
}
