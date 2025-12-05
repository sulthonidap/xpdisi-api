package order

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"xpdisi.id/api/database"
)

type deliveryOrderBody struct {
	OrderID []int  `json:"orderId"`
	Status  string `json:"status"`
}

func (u *Order) DeliveryOrder(c *gin.Context) {
	var form deliveryOrderBody

	if err := c.ShouldBind(&form); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get today time
	now := time.Now()

	// Update pickup status on order
	err := u.db.Model(&database.Order{}).
		Where("id IN ?", form.OrderID).
		Updates(database.Order{
			Status:     form.Status,
			PickupDate: &now}).Error
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Update Route Planning jika order ada dalam rencana rute
	go func() {
		for _, orderID := range form.OrderID {
			// Cek apakah order ada dalam route plan item
			var routePlanItem database.RoutePlanItem
			err := u.db.Where("order_id = ?", orderID).First(&routePlanItem).Error
			if err == nil {
				// Update status di route plan item
				routePlanItem.Status = form.Status
				routePlanItem.UpdatedAt = time.Now()
				if form.Status == "pickup" {
					routePlanItem.ActualTime = &now
				}
				u.db.Save(&routePlanItem)

				// Update route plan progress
				routeProgress := database.RouteProgress{
					RoutePlanItemID: int(routePlanItem.ID),
					Status:          form.Status,
					Timestamp:       time.Now(),
					Notes:           "Updated via /order/delivery endpoint",
				}
				u.db.Create(&routeProgress)
			}
		}
	}()

	c.JSON(http.StatusOK, gin.H{
		"message": "Order updated successfully",
	})
}
