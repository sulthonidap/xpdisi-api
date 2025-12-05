package route_planning

import (
	"net/http"
	"time"

	jwt "github.com/appleboy/gin-jwt/v2"
	"github.com/gin-gonic/gin"
	"xpdisi.id/api/database"
)

type updateRouteProgressBody struct {
	RoutePlanItemID int    `json:"routePlanItemId" binding:"required"`
	Status          string `json:"status" binding:"required"` // pickup, delivered, returned
	Latitude        string `json:"latitude"`
	Longitude       string `json:"longitude"`
	Address         string `json:"address"`
	Notes           string `json:"notes"`
}

type routeProgressResponse struct {
	ID              uint      `json:"id"`
	RoutePlanItemID int       `json:"routePlanItemId"`
	Status          string    `json:"status"`
	Latitude        string    `json:"latitude"`
	Longitude       string    `json:"longitude"`
	Address         string    `json:"address"`
	Timestamp       time.Time `json:"timestamp"`
	Notes           string    `json:"notes"`
}

// UpdateRouteProgress - Kurir update status pengiriman
func (r *RoutePlanning) UpdateRouteProgress(c *gin.Context) {
	var form updateRouteProgressBody
	if err := c.ShouldBind(&form); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get user ID from JWT claims
	claims := jwt.ExtractClaims(c)
	userID := int(claims["id"].(float64))

	// Validate status
	validStatuses := []string{"pickup", "delivered", "returned"}
	isValidStatus := false
	for _, status := range validStatuses {
		if form.Status == status {
			isValidStatus = true
			break
		}
	}

	if !isValidStatus {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid status. Must be one of: pickup, delivered, returned"})
		return
	}

	// Check if route plan item exists and belongs to this courier
	var routePlanItem database.RoutePlanItem
	err := r.db.Preload("RoutePlan").
		Where("id = ? AND route_plan_id IN (SELECT id FROM route_plans WHERE courier_id = ?)",
			form.RoutePlanItemID, userID).
		First(&routePlanItem).Error

	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Route plan item not found"})
		return
	}

	// Update route plan item status
	routePlanItem.Status = form.Status
	routePlanItem.UpdatedAt = time.Now()

	// Set actual time for delivered and returned status
	if form.Status == "delivered" || form.Status == "returned" {
		now := time.Now()
		routePlanItem.ActualTime = &now
	}

	if err := r.db.Save(&routePlanItem).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Create route progress record
	routeProgress := database.RouteProgress{
		RoutePlanItemID: form.RoutePlanItemID,
		Status:          form.Status,
		Latitude:        form.Latitude,
		Longitude:       form.Longitude,
		Address:         form.Address,
		Timestamp:       time.Now(),
		Notes:           form.Notes,
	}

	if err := r.db.Create(&routeProgress).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Update route plan completed orders count if status is delivered or returned
	if form.Status == "delivered" || form.Status == "returned" {
		var routePlan database.RoutePlan
		if err := r.db.Where("id = ?", routePlanItem.RoutePlanID).First(&routePlan).Error; err == nil {
			// Count completed orders
			var completedCount int64
			r.db.Model(&database.RoutePlanItem{}).
				Where("route_plan_id = ? AND status IN ?", routePlan.ID, []string{"delivered", "returned"}).
				Count(&completedCount)

			routePlan.CompletedOrders = int(completedCount)

			// Update route plan status to completed if all orders are completed
			if routePlan.CompletedOrders == routePlan.TotalOrders {
				routePlan.Status = "completed"
			} else {
				routePlan.Status = "active"
			}

			r.db.Save(&routePlan)
		}
	}

	// Return response
	response := routeProgressResponse{
		ID:              routeProgress.ID,
		RoutePlanItemID: routeProgress.RoutePlanItemID,
		Status:          routeProgress.Status,
		Latitude:        routeProgress.Latitude,
		Longitude:       routeProgress.Longitude,
		Address:         routeProgress.Address,
		Timestamp:       routeProgress.Timestamp,
		Notes:           routeProgress.Notes,
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Route progress updated successfully",
		"data":    response,
	})
}
