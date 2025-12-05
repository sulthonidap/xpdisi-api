package route_planning

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"xpdisi.id/api/database"
)

type adminRoutePlanResponse struct {
	ID              uint                         `json:"id"`
	CourierID       int                          `json:"courierId"`
	CourierName     string                       `json:"courierName"`
	PlanDate        time.Time                    `json:"planDate"`
	Status          string                       `json:"status"`
	TotalOrders     int                          `json:"totalOrders"`
	CompletedOrders int                          `json:"completedOrders"`
	Progress        float64                      `json:"progress"` // Percentage completed
	Items           []adminRoutePlanItemResponse `json:"items"`
	CreatedAt       time.Time                    `json:"createdAt"`
	UpdatedAt       time.Time                    `json:"updatedAt"`
}

type adminRoutePlanItemResponse struct {
	ID            uint       `json:"id"`
	OrderID       int        `json:"orderId"`
	SequenceOrder int        `json:"sequenceOrder"`
	Status        string     `json:"status"`
	EstimatedTime *time.Time `json:"estimatedTime"`
	ActualTime    *time.Time `json:"actualTime"`
	Notes         string     `json:"notes"`
	Order         struct {
		RefNo             string  `json:"refNo"`
		Name              string  `json:"name"`
		Phone             string  `json:"phone"`
		Address           string  `json:"address"`
		Distance          float64 `json:"distance"`
		LocationLatitude  string  `json:"locationLatitude"`
		LocationLongitude string  `json:"locationLongitude"`
	} `json:"order"`
}

// GetAdminRoutePlans - Admin melihat semua rencana rute
func (r *RoutePlanning) GetAdminRoutePlans(c *gin.Context) {
	// Get query parameters
	date := c.Query("date")
	courierID := c.Query("courierId")
	status := c.Query("status")

	// Build query
	query := r.db.Table("route_plans rp").
		Select("rp.*, u.fullname as courier_name").
		Joins("LEFT JOIN users u ON u.id = rp.courier_id")

	// Filter by date
	if date != "" {
		query = query.Where("DATE(rp.plan_date) = ?", date)
	}

	// Filter by courier
	if courierID != "" {
		query = query.Where("rp.courier_id = ?", courierID)
	}

	// Filter by status
	if status != "" {
		query = query.Where("rp.status = ?", status)
	}

	// Order by plan date and courier name
	query = query.Order("rp.plan_date DESC, u.fullname ASC")

	// Get route plans using raw query to avoid soft delete issues
	var routePlans []struct {
		ID              uint      `json:"id"`
		CourierID       int       `json:"courierId"`
		PlanDate        time.Time `json:"planDate"`
		Status          string    `json:"status"`
		TotalOrders     int       `json:"totalOrders"`
		CompletedOrders int       `json:"completedOrders"`
		CreatedAt       time.Time `json:"createdAt"`
		UpdatedAt       time.Time `json:"updatedAt"`
		CourierName     string    `json:"courierName"`
	}

	if err := query.Scan(&routePlans).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Transform to response format
	var result []adminRoutePlanResponse
	for _, plan := range routePlans {
		// Calculate progress percentage
		progress := 0.0
		if plan.TotalOrders > 0 {
			progress = float64(plan.CompletedOrders) / float64(plan.TotalOrders) * 100
		}

		// Get route plan items
		var items []database.RoutePlanItem
		r.db.Where("route_plan_id = ?", plan.ID).
			Order("sequence_order ASC").
			Find(&items)

		// Transform items
		var itemResponses []adminRoutePlanItemResponse
		for _, item := range items {
			// Get order details separately
			var order database.Order
			r.db.Table("orders").Where("id = ?", item.OrderID).First(&order)

			itemResp := adminRoutePlanItemResponse{
				ID:            item.ID,
				OrderID:       item.OrderID,
				SequenceOrder: item.SequenceOrder,
				Status:        item.Status,
				EstimatedTime: item.EstimatedTime,
				ActualTime:    item.ActualTime,
				Notes:         item.Notes,
			}

			// Set order details
			itemResp.Order.RefNo = order.RefNo
			itemResp.Order.Name = order.Name
			itemResp.Order.Phone = order.Phone
			itemResp.Order.Address = order.Address
			itemResp.Order.Distance = order.Distance
			itemResp.Order.LocationLatitude = order.LocationLatitude
			itemResp.Order.LocationLongitude = order.LocationLongitude

			itemResponses = append(itemResponses, itemResp)
		}

		planResp := adminRoutePlanResponse{
			ID:              plan.ID,
			CourierID:       plan.CourierID,
			CourierName:     plan.CourierName,
			PlanDate:        plan.PlanDate,
			Status:          plan.Status,
			TotalOrders:     plan.TotalOrders,
			CompletedOrders: plan.CompletedOrders,
			Progress:        progress,
			Items:           itemResponses,
			CreatedAt:       plan.CreatedAt,
			UpdatedAt:       plan.UpdatedAt,
		}

		result = append(result, planResp)
	}

	c.JSON(http.StatusOK, gin.H{
		"data": result,
	})
}

// GetAdminRoutePlanDetail - Admin melihat detail rencana rute tertentu
func (r *RoutePlanning) GetAdminRoutePlanDetail(c *gin.Context) {
	routePlanID := c.Param("id")

	var routePlan database.RoutePlan
	err := r.db.Preload("Items.Order").
		Where("id = ?", routePlanID).
		First(&routePlan).Error

	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Route plan not found"})
		return
	}

	// Get courier info
	var courier database.User
	r.db.Where("id = ?", routePlan.CourierID).First(&courier)

	// Calculate progress percentage
	progress := 0.0
	if routePlan.TotalOrders > 0 {
		progress = float64(routePlan.CompletedOrders) / float64(routePlan.TotalOrders) * 100
	}

	// Get route plan items
	var items []database.RoutePlanItem
	r.db.Where("route_plan_id = ?", routePlan.ID).
		Order("sequence_order ASC").
		Find(&items)

	// Transform items
	var itemResponses []adminRoutePlanItemResponse
	for _, item := range items {
		// Get order details separately
		var order database.Order
		r.db.Table("orders").Where("id = ?", item.OrderID).First(&order)

		itemResp := adminRoutePlanItemResponse{
			ID:            item.ID,
			OrderID:       item.OrderID,
			SequenceOrder: item.SequenceOrder,
			Status:        item.Status,
			EstimatedTime: item.EstimatedTime,
			ActualTime:    item.ActualTime,
			Notes:         item.Notes,
		}

		// Set order details
		itemResp.Order.RefNo = order.RefNo
		itemResp.Order.Name = order.Name
		itemResp.Order.Phone = order.Phone
		itemResp.Order.Address = order.Address
		itemResp.Order.Distance = order.Distance
		itemResp.Order.LocationLatitude = order.LocationLatitude
		itemResp.Order.LocationLongitude = order.LocationLongitude

		itemResponses = append(itemResponses, itemResp)
	}

	response := adminRoutePlanResponse{
		ID:              routePlan.ID,
		CourierID:       routePlan.CourierID,
		CourierName:     courier.Fullname,
		PlanDate:        routePlan.PlanDate,
		Status:          routePlan.Status,
		TotalOrders:     routePlan.TotalOrders,
		CompletedOrders: routePlan.CompletedOrders,
		Progress:        progress,
		Items:           itemResponses,
		CreatedAt:       routePlan.CreatedAt,
		UpdatedAt:       routePlan.UpdatedAt,
	}

	c.JSON(http.StatusOK, gin.H{
		"data": response,
	})
}
