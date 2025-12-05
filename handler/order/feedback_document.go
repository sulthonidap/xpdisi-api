package order

import (
	"fmt"
	"net/http"

	log "xpdisi.id/api/log"

	"github.com/gin-gonic/gin"
	"xpdisi.id/api/database"
)

type feedbackOrderForm struct {
	ID                  string `json:"id" form:"id"`
	FeedbackDescription string `json:"feedback_description" form:"feedback_description"`
}

// Feedback update order
func (u *Order) FeedbackOrder(c *gin.Context) {
	// Prepare order
	var form feedbackOrderForm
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
	updateData["FeedbackDescription"] = form.FeedbackDescription
	updateData["Feedback"] = true

	// Update the order
	err := database.DBConn.Model(&order).Updates(updateData).Error

	if err != nil {
		log.Error(err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "data": order})
}
