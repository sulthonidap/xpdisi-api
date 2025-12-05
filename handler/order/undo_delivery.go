package order

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"xpdisi.id/api/database"
)

type undoDeliveryBody struct {
	ID     []int  `json:"id" binding:"required"`
	Status string `json:"status"`
}

func (u *Order) UndoDelivery(c *gin.Context) {
	var form undoDeliveryBody
	if err := c.ShouldBind(&form); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	data := map[string]interface{}{
		"Status":     form.Status,
		"IsPending":  false,
		"Sending":    false,
		"PickupDate": (*string)(nil),
	}

	// Update order revert to status pickup
	var orders []database.Order
	database.DBConn.Where("id IN ?", form.ID).Find(&orders)
	if err := u.db.Model(orders).Updates(data).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, gin.H{
		"message": "Updated successfully",
	})

}
