package order

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type viewOrderIntegratorItem struct {
	ID             int64
	CreatedAt      string `json:"createdAt"`
	Status         string `json:"status"`
	PreprocessDate string `json:"preprocessDate"`
	ProcessDate    string `json:"processDate"`
	AssignedDate   string `json:"assignedDate"`
	PickupDate     string `json:"pickupDate"`
	FinishDate     string `json:"finishDate"`
	Resi           string `json:"resi"`
	Name           string `json:"name"`
	DeliveryNo     string `json:"delivery_no"`
	NoVisit        string `json:"no_visit"`
}

// ViewDocument show single Document
func (u *Order) ViewOrderIntegrator(c *gin.Context) {
	orderID := c.Param("orderId")

	// Get data order by integrator
	var data viewOrderIntegratorItem
	err := u.db.Table("orders").Where("id = ?", orderID).
		First(&data).Error

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": http.StatusInternalServerError, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "data": data})
}
