package route_planning

import (
	"net/http"
	"time"

	jwt "github.com/appleboy/gin-jwt/v2"
	"github.com/gin-gonic/gin"
	"xpdisi.id/api/database"
)

type saveRoutePlanBody struct {
	Date   string `json:"date" binding:"required"` // Format: YYYY-MM-DD
	Orders []struct {
		OrderID       int `json:"orderId" binding:"required"`
		SequenceOrder int `json:"sequenceOrder" binding:"required"`
	} `json:"orders" binding:"required"`
}

type routePlanResponse struct {
	ID          uint                    `json:"id"`
	PlanDate    time.Time               `json:"planDate"`
	Status      string                  `json:"status"`
	TotalOrders int                     `json:"totalOrders"`
	Items       []routePlanItemResponse `json:"items"`
}

type routePlanItemResponse struct {
	ID            uint       `json:"id"`
	OrderID       int        `json:"orderId"`
	SequenceOrder int        `json:"sequenceOrder"`
	Status        string     `json:"status"`
	EstimatedTime *time.Time `json:"estimatedTime"`
	Notes         string     `json:"notes"`
	Order         struct {
		RefNo   string `json:"refNo"`
		Name    string `json:"name"`
		Phone   string `json:"phone"`
		Address string `json:"address"`
	} `json:"order"`
}

// SaveRoutePlan - Kurir menyimpan rencana rute
func (r *RoutePlanning) SaveRoutePlan(c *gin.Context) {
	var form saveRoutePlanBody
	if err := c.ShouldBind(&form); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get user ID from JWT claims
	claims := jwt.ExtractClaims(c)
	userID := int(claims["id"].(float64))

	// Parse date
	planDate, err := time.Parse("2006-01-02", form.Date)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid date format"})
		return
	}

	// Check if route plan already exists for this date
	var existingRoutePlan database.RoutePlan
	err = r.db.Where("courier_id = ? AND DATE(plan_date) = ?", userID, form.Date).First(&existingRoutePlan).Error

	var routePlan database.RoutePlan
	if err != nil {
		// Create new route plan
		routePlan = database.RoutePlan{
			CourierID:       userID,
			PlanDate:        planDate,
			Status:          "planned",
			TotalOrders:     len(form.Orders),
			CompletedOrders: 0,
		}

		if err := r.db.Create(&routePlan).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
	} else {
		// Update existing route plan
		routePlan = existingRoutePlan
		routePlan.TotalOrders = len(form.Orders)
		routePlan.Status = "planned"

		if err := r.db.Save(&routePlan).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		// Delete existing items
		if err := r.db.Where("route_plan_id = ?", routePlan.ID).Delete(&database.RoutePlanItem{}).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
	}

	// Create route plan items
	var routePlanItems []database.RoutePlanItem
	for _, order := range form.Orders {
		item := database.RoutePlanItem{
			RoutePlanID:   int(routePlan.ID),
			OrderID:       order.OrderID,
			SequenceOrder: order.SequenceOrder,
			Status:        "planned",
		}
		routePlanItems = append(routePlanItems, item)
	}

	if err := r.db.Create(&routePlanItems).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Get the created route plan with items and orders
	var result routePlanResponse
	err = r.db.Preload("Items.Order").
		Where("id = ?", routePlan.ID).
		First(&routePlan).Error

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Transform to response format
	result = routePlanResponse{
		ID:          routePlan.ID,
		PlanDate:    routePlan.PlanDate,
		Status:      routePlan.Status,
		TotalOrders: routePlan.TotalOrders,
	}

	for _, item := range routePlan.Items {
		itemResp := routePlanItemResponse{
			ID:            item.ID,
			OrderID:       item.OrderID,
			SequenceOrder: item.SequenceOrder,
			Status:        item.Status,
			EstimatedTime: item.EstimatedTime,
			Notes:         item.Notes,
		}

		if item.Order.ID != 0 {
			itemResp.Order.RefNo = item.Order.RefNo
			itemResp.Order.Name = item.Order.Name
			itemResp.Order.Phone = item.Order.Phone
			itemResp.Order.Address = item.Order.Address
		}

		result.Items = append(result.Items, itemResp)
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Route plan saved successfully",
		"data":    result,
	})
}
