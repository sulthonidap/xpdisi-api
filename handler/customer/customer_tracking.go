package customer

import (
	"net/http"
	"time"

	jwt "github.com/appleboy/gin-jwt/v2"
	"github.com/gin-gonic/gin"
	"github.com/golang-module/carbon/v2"
	"xpdisi.id/api/database"
)

type data struct {
	ID                int    `json:"ID"`
	Status            string `json:"status"`
	CreatedAt         time.Time
	PreprocessDate    *time.Time `json:"preprocessDate"`
	ProcessDate       *time.Time `json:"processDate"`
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
	LocationAddress   string     `json:"locationAddress"`
	LocationLatitude  string     `json:"locationLatitude"`
	LocationLongitude string     `json:"locationLongitude"`
}

func OrderTracking(c *gin.Context) {
	var order database.Order

	tz := c.Query("tz")
	if tz == "" {
		tz = "Asia/Jakarta"
	}

	// Set today time
	today := carbon.SetTimezone(tz).Now()
	startOfCurrentDay := today.StartOfDay().Carbon2Time()
	endOfCurrentDay := today.EndOfDay().Carbon2Time()

	// Get order's data
	claims := jwt.ExtractClaims(c)
	err := database.DBConn.
		Where("customer_id = ?", claims["id"]).
		Where("is_paid IS TRUE").
		Where("created_at BETWEEN ? AND ?", startOfCurrentDay, endOfCurrentDay).
		Preload("MitraProduct").
		Preload("MitraProduct.Product").
		Preload("User").
		Find(&order).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	out := data{}

	if order.ID != 0 {
		out = data{
			ID:                int(order.ID),
			Status:            order.Status,
			CreatedAt:         order.CreatedAt,
			PreprocessDate:    order.PreprocessDate,
			ProcessDate:       order.ProcessDate,
			AssignedDate:      order.AssignedDate,
			PickupDate:        order.PickupDate,
			FinishDate:        order.FinishDate,
			Name:              order.Name,
			Phone:             order.Phone,
			RefNo:             order.RefNo,
			ProductName:       order.MitraProduct.Product.Name,
			Courier:           order.User.Fullname,
			Resi:              order.Resi,
			IsPending:         order.IsPending,
			IsPendingReason:   order.IsPendingReason,
			PendingDate:       order.PendingDate,
			LocationAddress:   order.LocationAddress,
			LocationLatitude:  order.LocationLatitude,
			LocationLongitude: order.LocationLongitude,
		}
	}

	c.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "data": out})

}
