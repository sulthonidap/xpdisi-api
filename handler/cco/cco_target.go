package cco

import (
	"fmt"
	"net/http"
	"strconv"

	"math"

	jwt "github.com/appleboy/gin-jwt/v2"
	"github.com/gin-gonic/gin"
	"xpdisi.id/api/database"
	log "xpdisi.id/api/log"
)

type ccoTargetForm struct {
	ID          *int `json:"id"`
	Month       int  `json:"month" binding:"required"`
	Year        int  `json:"year" binding:"required"`
	TargetOrder int  `json:"targetOrder" binding:"required"`
	UserID      int  `json:"userID" binding:"required"`
}

// AddCcoTarget add and update CCO target
func (c *Cco) AddCcoTarget(ctx *gin.Context) {
	// Bind form
	var form ccoTargetForm
	if err := ctx.ShouldBind(&form); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Process request
	var err error
	var ops string
	if form.ID != nil {
		// Edit mode
		ops = "Update a CCO target data: " + strconv.Itoa(*form.ID)

		var ccoTarget database.CcoTarget
		c.db.First(&ccoTarget, form.ID)

		ccoTarget.UserID = form.UserID
		ccoTarget.Month = form.Month
		ccoTarget.Year = form.Year
		ccoTarget.TargetOrder = form.TargetOrder

		err = c.db.Save(&ccoTarget).Error

	} else {
		// Insert mode
		ops = "Add a new CCO target"
		newCcoTarget := database.CcoTarget{
			Month:       form.Month,
			Year:        form.Year,
			TargetOrder: form.TargetOrder,
			UserID:      form.UserID,
		}
		err = c.db.Create(&newCcoTarget).Error
	}

	if err != nil {
		log.Error(err)
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Activity log
	claims := jwt.ExtractClaims(ctx)
	database.AddActivity(
		claims["phone"].(string),
		ops,
		ctx)

	ctx.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "message": "Success add a CCO target"})
}

// ListCcoTarget list CCO targets
func (c *Cco) ListCcoTarget(ctx *gin.Context) {
	var targets []database.CcoTarget
	err := c.db.
		Preload("User").Preload("User.Mitra").Preload("User.Integrator").
		Where("user_id = ?", ctx.Params.ByName("userId")).
		Find(&targets).Error
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Add order count for each target
	type CcoTargetWithOrderCount struct {
		database.CcoTarget
		OrderCount int64 `json:"orderCount"`
	}

	var targetsWithOrderCount []CcoTargetWithOrderCount

	for _, target := range targets {
		var orderCount int64
		// Count total orders in the same mitra as CCO user in the SAME month and year as the target
		c.db.Model(&database.Order{}).
			Joins("JOIN users ON users.id = ?", target.UserID).
			Where("orders.mitra_id = users.mitra_id AND MONTH(orders.created_at) = ? AND YEAR(orders.created_at) = ?",
				target.Month, target.Year).
			Count(&orderCount)

		targetWithCount := CcoTargetWithOrderCount{
			CcoTarget:  target,
			OrderCount: orderCount,
		}
		targetsWithOrderCount = append(targetsWithOrderCount, targetWithCount)
	}

	ctx.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "data": targetsWithOrderCount})
}

// ListAllCcoTarget list all CCO targets with user info
func (c *Cco) ListAllCcoTarget(ctx *gin.Context) {
	var targets []database.CcoTarget
	err := c.db.
		Preload("User").
		Order("created_at DESC").
		Find(&targets).Error
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "data": targets})
}

// ListAllCcoTargetWithPagination list all CCO targets with pagination for datatable
func (c *Cco) ListAllCcoTargetWithPagination(ctx *gin.Context) {
	// Get query parameters
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "10"))
	search := ctx.Query("search")
	month := ctx.Query("month")
	year := ctx.Query("year")
	includeOrderCount := ctx.Query("includeOrderCount") == "true"

	// Calculate offset
	offset := (page - 1) * limit

	// Build query
	query := c.db.Preload("User").Preload("User.Mitra").Preload("User.Integrator")

	// Add search filter
	if search != "" {
		query = query.Joins("JOIN users ON users.id = cco_targets.user_id").
			Where("users.fullname LIKE ? OR users.username LIKE ?", "%"+search+"%", "%"+search+"%")
	}

	// Add month filter
	if month != "" {
		query = query.Where("cco_targets.month = ?", month)
	}

	// Add year filter
	if year != "" {
		query = query.Where("cco_targets.year = ?", year)
	}

	// Get total count
	var total int64
	query.Model(&database.CcoTarget{}).Count(&total)

	// Get paginated data
	var targets []database.CcoTarget
	err := query.Order("cco_targets.created_at DESC").
		Offset(offset).
		Limit(limit).
		Find(&targets).Error

	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Debug: Log the query and results
	log.Info("CCO Targets Query Debug:")
	log.Info(fmt.Sprintf("Page: %d, Limit: %d, Month: %s, Year: %s", page, limit, month, year))
	log.Info(fmt.Sprintf("Total targets found: %d", len(targets)))
	for i, target := range targets {
		log.Info(fmt.Sprintf("Target %d: ID=%d, UserID=%d, Month=%d, Year=%d, TargetOrder=%d",
			i+1, target.ID, target.UserID, target.Month, target.Year, target.TargetOrder))
	}

	// Calculate total pages
	totalPages := int(math.Ceil(float64(total) / float64(limit)))

	// If includeOrderCount is true, add order count for each CCO target
	if includeOrderCount && month != "" && year != "" {

		// Create response with order count
		type CcoTargetWithOrderCount struct {
			database.CcoTarget
			OrderCount int64 `json:"orderCount"`
		}

		var targetsWithOrderCount []CcoTargetWithOrderCount

		for _, target := range targets {
			var orderCount int64
			// Count total orders in the same mitra as CCO user in the SAME month and year as the target
			c.db.Model(&database.Order{}).
				Joins("JOIN users ON users.id = ?", target.UserID).
				Where("orders.mitra_id = users.mitra_id AND MONTH(orders.created_at) = ? AND YEAR(orders.created_at) = ?",
					target.Month, target.Year).
				Count(&orderCount)

			targetWithCount := CcoTargetWithOrderCount{
				CcoTarget:  target,
				OrderCount: orderCount,
			}
			targetsWithOrderCount = append(targetsWithOrderCount, targetWithCount)
		}

		ctx.JSON(http.StatusOK, gin.H{
			"status": http.StatusOK,
			"data":   targetsWithOrderCount,
			"pagination": gin.H{
				"page":       page,
				"limit":      limit,
				"total":      total,
				"totalPages": totalPages,
			},
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"status": http.StatusOK,
		"data":   targets,
		"pagination": gin.H{
			"page":       page,
			"limit":      limit,
			"total":      total,
			"totalPages": totalPages,
		},
	})
}

// ListCcoUsers list all users with role CCO
func (c *Cco) ListCcoUsers(ctx *gin.Context) {
	// Check if role parameter is provided (for compatibility with frontend)
	role := ctx.Query("role")

	// If role is specified and not 'cco', return empty array
	if role != "" && role != "cco" {
		ctx.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "data": []interface{}{}})
		return
	}

	var users []database.User
	err := c.db.
		Where("role = ? AND active = ?", "cco", true).
		Select("id, username, fullname, phone").
		Order("fullname ASC").
		Find(&users).Error

	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "data": users})
}
