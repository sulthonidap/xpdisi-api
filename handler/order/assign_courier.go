package order

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"xpdisi.id/api/database"
)

type assignCourierBody struct {
	UserID       int    `json:"userId"`
	OrderID      []int  `json:"orderId"`
	Status       string `json:"status"`
	AssignedByID int    `json:"assignedByID"`
}

func (u *Order) AssignCourier(c *gin.Context) {
	var form assignCourierBody

	if err := c.ShouldBind(&form); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get today time
	now := time.Now()

	// Update assigned status on order
	err := u.db.Model(&database.Order{}).
		Where("id IN ?", form.OrderID).
		Updates(database.Order{
			UserID:       &form.UserID,
			Status:       form.Status,
			AssignedByID: &form.AssignedByID,
			AssignedDate: &now}).Error
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Courier assigned",
	})
}
