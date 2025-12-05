package order

import (
	"fmt"
	"net/http"

	log "xpdisi.id/api/log"

	"github.com/gin-gonic/gin"
	"xpdisi.id/api/database"
)

type compeleOrderOPSform struct {
	ID           string `json:"id" form:"id"`
	Status       string `json:"status" form:"status"`
	Description  string `json:"description" form:"description"`
	Longitude    string `json:"longitude" form:"longitude"`
	Latitude     string `json:"latitude" form:"latitude"`
	Photo        string `json:"photo" form:"photo"`
	AssignedByID *int   `json:"assigned_by_id" form:"assigned_by_id"`
	AssignedDate string `json:"assigned_date" form:"assigned_date"`
	PickupDate   string `json:"pickup_date" form:"pickup_date"`
	PODDate      string `json:"pod_date" form:"pod_date"`
	FinishDate   string `json:"finish_date" form:"finish_date"`
	UserID       *int   `json:"user_id" form:"user_id"`
}

// Feedback update order
func (u *Order) CompeleOrderOPS(c *gin.Context) {
	// Prepare order
	var form compeleOrderOPSform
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
	updateData["status"] = "delivered"
	updateData["description"] = form.Description
	updateData["longitude"] = form.Longitude
	updateData["latitude"] = form.Latitude
	updateData["photo"] = form.Photo
	updateData["assigned_by_id"] = 7 // hardcode user GOJEK
	updateData["assigned_date"] = order.ProcessDate
	updateData["pickup_date"] = order.ProcessDate
	updateData["pod_date"] = order.ProcessDate
	updateData["finish_date"] = order.ProcessDate
	updateData["user_id"] = 7

	// Update the order
	err := database.DBConn.Model(&order).Updates(updateData).Error

	if err != nil {
		log.Error(err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "data": order})
}
