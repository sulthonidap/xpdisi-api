package order

import (
	"fmt"
	"net/http"

	log "xpdisi.id/api/log"

	"github.com/gin-gonic/gin"
	"xpdisi.id/api/database"
)

type orderEditForm struct {
	RefNo     string `json:"refNo" form:"refNo"`
	Name      string `json:"name" form:"name"`
	Address   string `json:"address" form:"address"`
	Benchmark string `json:"benchmark" form:"benchmark"`
	Phone     string `json:"phone" form:"phone"`
	Queue     string `json:"queue" form:"queue"`
}

func (u *Order) EditOrder(c *gin.Context) {
	// Prepare form
	var form orderEditForm
	if err := c.ShouldBind(&form); err != nil {
		log.Error(err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get order
	id := c.Param("orderId")
	var order database.Order
	database.DBConn.
		Where("id = ?", id).
		First(&order)

	if order.ID == 0 {
		log.Error("Order not found")
		c.JSON(http.StatusNotFound, gin.H{"error": fmt.Errorf("order not found")})
		return
	}

	// Update order
	err := database.DBConn.Model(&order).Updates(database.Order{
		RefNo:     form.RefNo,
		Name:      form.Name,
		Address:   form.Address,
		Benchmark: form.Benchmark,
		Phone:     form.Phone,
		Queue:     form.Queue,
	}).Error

	if err != nil {
		log.Error(err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "data": order})
}
