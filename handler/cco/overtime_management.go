package cco

import (
	"net/http"
	"strconv"
	"time"

	jwt "github.com/appleboy/gin-jwt/v2"
	"github.com/gin-gonic/gin"
	"xpdisi.id/api/database"
	log "xpdisi.id/api/log"
)

type overtimeRequestForm struct {
	ID       *int    `json:"id"`
	UserID   int     `json:"userID" binding:"required"`
	Date     string  `json:"date" binding:"required"`     // YYYY-MM-DD
	Duration float64 `json:"duration" binding:"required"` // Durasi lembur (jam)
	Reason   string  `json:"reason"`
	Notes    string  `json:"notes"`
}

type overtimeApprovalForm struct {
	Status string `json:"status" binding:"required"` // approved, rejected
	Notes  string `json:"notes"`
}

// SubmitOvertimeRequest submit new overtime request
func (c *Cco) SubmitOvertimeRequest(ctx *gin.Context) {
	var form overtimeRequestForm
	if err := ctx.ShouldBind(&form); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Validate date format (support both YYYY-MM-DD and ISO datetime)
	var overtimeDate time.Time
	var err error

	// Try parsing as ISO datetime first, then as date only
	if overtimeDate, err = time.Parse("2006-01-02T15:04:05Z", form.Date); err != nil {
		if overtimeDate, err = time.Parse("2006-01-02", form.Date); err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid date format. Use YYYY-MM-DD or ISO datetime"})
			return
		}
	}

	// COMMENT: Allow overtime request for past dates - may need validation in future
	// Validate duration
	if form.Duration <= 0 {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Duration must be greater than 0"})
		return
	}

	// COMMENT: No duration limit - admin has full control
	// Check for existing overtime request on the same date
	var existingOvertime database.OvertimeRequest
	err = c.db.Where("user_id = ? AND date = ? AND status IN (?)",
		form.UserID, overtimeDate.Format("2006-01-02"), []string{"pending", "approved"}).
		First(&existingOvertime).Error
	if err == nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Overtime request already exists for this date"})
		return
	}

	// Get current user from JWT
	claims := jwt.ExtractClaims(ctx)

	// Create overtime request
	newOvertime := database.OvertimeRequest{
		UserID:   form.UserID,
		Date:     overtimeDate.Format("2006-01-02"), // Ensure YYYY-MM-DD format
		Duration: form.Duration,
		Reason:   form.Reason,
		Status:   "pending",
		Notes:    form.Notes,
	}

	err = c.db.Create(&newOvertime).Error
	if err != nil {
		log.Error(err)
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Activity log
	database.AddActivity(
		claims["phone"].(string),
		"Submit overtime request for user: "+strconv.Itoa(form.UserID),
		ctx)

	ctx.JSON(http.StatusOK, gin.H{
		"status":  http.StatusOK,
		"message": "Success submit overtime request",
		"data":    newOvertime,
	})
}

// ListOvertimeRequests list all overtime requests
func (c *Cco) ListOvertimeRequests(ctx *gin.Context) {
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "10"))
	userId := ctx.Query("userId")
	status := ctx.Query("status")
	date := ctx.Query("date")

	offset := (page - 1) * limit

	query := c.db.Preload("User").Preload("Approver")

	// COMMENT: Global view - no mitra filtering for now
	if userId != "" {
		query = query.Where("overtime_requests.user_id = ?", userId)
	}

	if status != "" {
		query = query.Where("overtime_requests.status = ?", status)
	}

	if date != "" {
		query = query.Where("overtime_requests.date = ?", date)
	}

	var total int64
	query.Model(&database.OvertimeRequest{}).Count(&total)

	var overtimeRequests []database.OvertimeRequest
	err := query.Order("overtime_requests.created_at DESC").
		Offset(offset).
		Limit(limit).
		Find(&overtimeRequests).Error

	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	totalPages := int((total + int64(limit) - 1) / int64(limit))

	ctx.JSON(http.StatusOK, gin.H{
		"status": http.StatusOK,
		"data":   overtimeRequests,
		"pagination": gin.H{
			"page":       page,
			"limit":      limit,
			"total":      total,
			"totalPages": totalPages,
		},
	})
}

// ViewOvertimeRequest view single overtime request
func (c *Cco) ViewOvertimeRequest(ctx *gin.Context) {
	requestID := ctx.Param("id")

	var overtimeRequest database.OvertimeRequest
	err := c.db.Preload("User").Preload("Approver").Where("id = ?", requestID).First(&overtimeRequest).Error
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "Overtime request not found"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"status": http.StatusOK,
		"data":   overtimeRequest,
	})
}

// ApproveOvertimeRequest approve or reject overtime request
func (c *Cco) ApproveOvertimeRequest(ctx *gin.Context) {
	requestID := ctx.Param("id")

	var form overtimeApprovalForm
	if err := ctx.ShouldBind(&form); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Validate status
	if form.Status != "approved" && form.Status != "rejected" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Status must be 'approved' or 'rejected'"})
		return
	}

	// Get overtime request
	var overtimeRequest database.OvertimeRequest
	err := c.db.Where("id = ?", requestID).First(&overtimeRequest).Error
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "Overtime request not found"})
		return
	}

	// Check if already processed
	if overtimeRequest.Status != "pending" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Overtime request already processed"})
		return
	}

	// Get current user from JWT
	claims := jwt.ExtractClaims(ctx)
	var approvedBy int
	if id, ok := claims["id"].(float64); ok {
		approvedBy = int(id)
	} else if idStr, ok := claims["id"].(string); ok {
		approvedBy, _ = strconv.Atoi(idStr)
	}

	// Update overtime request
	overtimeRequest.Status = form.Status
	overtimeRequest.ApprovedBy = &approvedBy
	now := time.Now().Format("2006-01-02 15:04:05")
	overtimeRequest.ApprovedAt = &now
	overtimeRequest.Notes = form.Notes

	// Ensure date format is correct for database (YYYY-MM-DD)
	if overtimeRequest.Date != "" {
		// Parse the date and reformat it to YYYY-MM-DD
		var parsedDate time.Time
		var err error

		// Try different date formats
		if parsedDate, err = time.Parse("2006-01-02T15:04:05Z", overtimeRequest.Date); err != nil {
			if parsedDate, err = time.Parse("2006-01-02T15:04:05-07:00", overtimeRequest.Date); err != nil {
				if parsedDate, err = time.Parse("2006-01-02 15:04:05", overtimeRequest.Date); err != nil {
					if parsedDate, err = time.Parse("2006-01-02", overtimeRequest.Date); err != nil {
						// If all parsing fails, log error but continue
						log.Error("Failed to parse overtime date: " + overtimeRequest.Date)
					}
				}
			}
		}

		// If parsing succeeded, format to YYYY-MM-DD
		if err == nil {
			overtimeRequest.Date = parsedDate.Format("2006-01-02")
		}
	}

	err = c.db.Save(&overtimeRequest).Error
	if err != nil {
		log.Error(err)
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Activity log
	action := "Approve overtime request"
	if form.Status == "rejected" {
		action = "Reject overtime request"
	}
	database.AddActivity(
		claims["phone"].(string),
		action+": "+requestID,
		ctx)

	ctx.JSON(http.StatusOK, gin.H{
		"status":  http.StatusOK,
		"message": "Success " + form.Status + " overtime request",
		"data":    overtimeRequest,
	})
}

// DeleteOvertimeRequest delete overtime request
func (c *Cco) DeleteOvertimeRequest(ctx *gin.Context) {
	requestID := ctx.Param("id")

	// Check if overtime request exists
	var overtimeRequest database.OvertimeRequest
	err := c.db.Where("id = ?", requestID).First(&overtimeRequest).Error
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "Overtime request not found"})
		return
	}

	// Delete overtime request (allow delete for any status)
	err = c.db.Where("id = ?", requestID).Delete(&database.OvertimeRequest{}).Error
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Activity log
	claims := jwt.ExtractClaims(ctx)
	database.AddActivity(
		claims["phone"].(string),
		"Delete overtime request: "+requestID+" (status: "+overtimeRequest.Status+")",
		ctx)

	ctx.JSON(http.StatusOK, gin.H{
		"status":  http.StatusOK,
		"message": "Success delete overtime request",
	})
}

// GetOvertimeSummary get overtime summary for user
func (c *Cco) GetOvertimeSummary(ctx *gin.Context) {
	userID := ctx.Param("userId")
	year := ctx.DefaultQuery("year", strconv.Itoa(time.Now().Year()))

	// Get approved overtime requests for the year
	var overtimeRequests []database.OvertimeRequest
	err := c.db.Where("user_id = ? AND status = ? AND YEAR(date) = ?", userID, "approved", year).
		Order("date ASC").
		Find(&overtimeRequests).Error
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Calculate summary
	var totalHours float64
	var totalDays int
	monthlyHours := make(map[string]float64)

	for _, req := range overtimeRequests {
		totalHours += req.Duration
		totalDays++

		// Parse date to get month
		if date, err := time.Parse("2006-01-02", req.Date); err == nil {
			month := date.Format("2006-01")
			monthlyHours[month] += req.Duration
		}
	}

	ctx.JSON(http.StatusOK, gin.H{
		"status": http.StatusOK,
		"data": gin.H{
			"userId":           userID,
			"year":             year,
			"totalHours":       totalHours,
			"totalDays":        totalDays,
			"monthlyHours":     monthlyHours,
			"overtimeRequests": overtimeRequests,
		},
	})
}
