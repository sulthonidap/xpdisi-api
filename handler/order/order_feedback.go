package order

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"xpdisi.id/api/database"
	log "xpdisi.id/api/log"
)

type OrderFeedback struct {
	ID      int    `json:"id"`
	Comment string `json:"comment"`
}

func (o *Order) OrderFeedback(c *gin.Context) {

	var form OrderFeedback
	if err := c.ShouldBind(&form); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var err error

	// Create feedback on order
	newFeedback := database.OrderFeedback{
		OrderID: int(form.ID),
		Comment: form.Comment,
	}
	err = database.DBConn.Create(&newFeedback).Error

	if err != nil {
		log.Error(err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
}

func (o *Order) GetOrderFeedback(c *gin.Context) {

	var listorderfeedback []database.OrderFeedback

	// Get feedback by order
	err := database.DBConn.
		Where("order_id = ?", c.Params.ByName("orderId")).
		Find(&listorderfeedback).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "data": listorderfeedback})

}
