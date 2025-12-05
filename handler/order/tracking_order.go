package order

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"xpdisi.id/api/database"
)

type data struct {
	ID                int    `json:"ID"`
	Status            string `json:"status"`
	CreatedAt         time.Time
	HandoverDate      *time.Time `json:"handoverDate"`
	AssignedDate      *time.Time `json:"assignedDate"`
	PickupDate        *time.Time `json:"pickupDate"`
	FinishDate        *time.Time `json:"finishDate"`
	Name              string     `json:"name"`
	Phone             string     `json:"phone"`
	RefNo             string     `json:"refNo"`
	ProductName       string     `json:"productName"`
	Courier           string     `json:"courier"`
	Resi              string     `json:"resi"`
	IsPending         bool       `json:"isPending"`
	IsPendingReason   string     `json:"isPendingReason"`
	PendingDate       *time.Time `json:"pendingDate"`
	LocationLatitude  string     `json:"locationLatitude"`
	LocationLongitude string     `json:"locationLongitude"`
	UserID            int        `json:"UserID"`
}

func (u *Order) Tracking(c *gin.Context) {
	var order database.Order

	resi := c.Params.ByName("resi")

	// Get data order
	u.db.
		Where("resi = ?", resi).
		Preload("MitraProduct").
		Preload("MitraProduct.Product").
		Preload("User").
		Find(&order)

	out := data{}

	if order.ID != 0 {
		out = data{
			ID:                int(order.ID),
			Status:            order.Status,
			CreatedAt:         order.CreatedAt,
			HandoverDate:      order.HandoverDate,
			AssignedDate:      order.AssignedDate,
			PickupDate:        order.PickupDate,
			FinishDate:        order.FinishDate,
			Name:              order.Name,
			Phone:             order.Phone,
			RefNo:             order.RefNo,
			ProductName:       order.MitraProduct.Product.Name,
			Courier:           order.User.Fullname,
			UserID:            int(order.User.ID),
			Resi:              order.Resi,
			IsPending:         order.IsPending,
			IsPendingReason:   order.IsPendingReason,
			PendingDate:       order.PendingDate,
			LocationLatitude:  order.LocationLatitude,
			LocationLongitude: order.LocationLongitude,
		}
	}

	c.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "data": out})

}
