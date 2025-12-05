package route_planning

import (
	"net/http"
	"time"

	jwt "github.com/appleboy/gin-jwt/v2"
	"github.com/gin-gonic/gin"
)

type courierOrderItem struct {
	ID            uint       `json:"id"`
	RefNo         string     `json:"refNo"`
	Name          string     `json:"name"`
	Phone         string     `json:"phone"`
	Address       string     `json:"address"`
	Status        string     `json:"status"`
	AssignedDate  *time.Time `json:"assignedDate"`
	Distance      float64    `json:"distance"`
	Latitude      string     `json:"latitude"`
	Longitude     string     `json:"longitude"`
	Benchmark     string     `json:"benchmark"`
	IsInRoute     bool       `json:"isInRoute"` // Apakah sudah ada dalam rencana rute
	RoutePlanID   *uint      `json:"routePlanID"`
	SequenceOrder *int       `json:"sequenceOrder"`
}

// GetCourierOrders - Kurir melihat order yang ditugaskan kepadanya
func (r *RoutePlanning) GetCourierOrders(c *gin.Context) {
	// Get user ID from JWT claims
	claims := jwt.ExtractClaims(c)
	userID := int(claims["id"].(float64))

	// Get query parameters
	date := c.Query("date")
	status := c.Query("status")

	// Default to today if no date provided
	if date == "" {
		date = time.Now().Format("2006-01-02")
	}

	// Parse date
	planDate, err := time.Parse("2006-01-02", date)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid date format"})
		return
	}

	// Build query for orders assigned to this courier
	query := r.db.Table("orders o").
		Select("o.id, o.ref_no, o.name, o.phone, o.address, o.status, o.assigned_date, o.distance, o.latitude, o.longitude, o.benchmark, rp.id as route_plan_id, rpi.sequence_order").
		Joins("LEFT JOIN route_plans rp ON rp.courier_id = o.user_id AND DATE(rp.plan_date) = ?", planDate.Format("2006-01-02")).
		Joins("LEFT JOIN route_plan_items rpi ON rpi.route_plan_id = rp.id AND rpi.order_id = o.id").
		Where("o.user_id = ?", userID).
		Where("o.status IN ?", []string{"assigned", "pickup"})

	// Filter by status if provided
	if status != "" {
		query = query.Where("o.status = ?", status)
	}

	// Get orders
	var orders []courierOrderItem
	if err := query.Find(&orders).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Transform data
	var result []courierOrderItem
	for _, order := range orders {
		item := courierOrderItem{
			ID:            order.ID,
			RefNo:         order.RefNo,
			Name:          order.Name,
			Phone:         order.Phone,
			Address:       order.Address,
			Status:        order.Status,
			AssignedDate:  order.AssignedDate,
			Distance:      order.Distance,
			Latitude:      order.Latitude,
			Longitude:     order.Longitude,
			Benchmark:     order.Benchmark,
			IsInRoute:     order.RoutePlanID != nil,
			RoutePlanID:   order.RoutePlanID,
			SequenceOrder: order.SequenceOrder,
		}
		result = append(result, item)
	}

	// Count statistics
	totalOrders := len(result)
	inRouteCount := 0
	notInRouteCount := 0

	for _, order := range result {
		if order.IsInRoute {
			inRouteCount++
		} else {
			notInRouteCount++
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"data": result,
		"date": date,
		"summary": gin.H{
			"totalOrders": totalOrders,
			"inRoute":     inRouteCount,
			"notInRoute":  notInRouteCount,
			"inRoutePercentage": func() float64 {
				if totalOrders > 0 {
					return float64(inRouteCount) / float64(totalOrders) * 100
				}
				return 0
			}(),
		},
	})
}
