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

type leaveRequestForm struct {
	ID             *int   `json:"id"`
	UserID         int    `json:"userID" binding:"required"`
	LeaveType      string `json:"leaveType" binding:"required"` // sakit, cuti, izin
	StartDate      string `json:"startDate" binding:"required"` // YYYY-MM-DD
	EndDate        string `json:"endDate" binding:"required"`   // YYYY-MM-DD
	Reason         string `json:"reason"`
	Notes          string `json:"notes"`
	IsAdminCreated bool   `json:"isAdminCreated"`
}

type leaveApprovalForm struct {
	Status          string `json:"status" binding:"required"` // approved, rejected
	RejectionReason string `json:"rejectionReason"`
	Notes           string `json:"notes"`
}

type leaveBalanceForm struct {
	UserID         int `json:"userID" binding:"required"`
	Year           int `json:"year" binding:"required"`
	TotalLeave     int `json:"totalLeave"`
	UsedLeave      int `json:"usedLeave"`
	RemainingLeave int `json:"remainingLeave"`
	SickLeave      int `json:"sickLeave"`
	OtherLeave     int `json:"otherLeave"`
}

// SubmitLeaveRequest submit new leave request
func (c *Cco) SubmitLeaveRequest(ctx *gin.Context) {
	var form leaveRequestForm
	if err := ctx.ShouldBind(&form); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Validate and parse date format (support both YYYY-MM-DD and ISO datetime)
	var startDate, endDate time.Time
	var err error

	// Try parsing as ISO datetime first, then as date only
	if startDate, err = time.Parse("2006-01-02T15:04:05Z", form.StartDate); err != nil {
		if startDate, err = time.Parse("2006-01-02", form.StartDate); err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid start date format. Use YYYY-MM-DD or ISO datetime"})
			return
		}
	}

	if endDate, err = time.Parse("2006-01-02T15:04:05Z", form.EndDate); err != nil {
		if endDate, err = time.Parse("2006-01-02", form.EndDate); err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid end date format. Use YYYY-MM-DD or ISO datetime"})
			return
		}
	}

	// Validate date range
	if endDate.Before(startDate) {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "End date cannot be before start date"})
		return
	}

	// Calculate duration
	duration := int(endDate.Sub(startDate).Hours()/24) + 1

	// Check for overlapping leave requests
	var existingLeave database.LeaveRequest
	err = c.db.Where("user_id = ? AND status IN (?) AND ((start_date <= ? AND end_date >= ?) OR (start_date <= ? AND end_date >= ?))",
		form.UserID, []string{"pending", "approved"}, form.StartDate, form.StartDate, form.EndDate, form.EndDate).
		First(&existingLeave).Error
	if err == nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Leave request overlaps with existing approved or pending leave"})
		return
	}

	// Get current user from JWT
	claims := jwt.ExtractClaims(ctx)
	var submittedBy int
	if id, ok := claims["id"].(float64); ok {
		submittedBy = int(id)
	} else if idStr, ok := claims["id"].(string); ok {
		submittedBy, _ = strconv.Atoi(idStr)
	}

	// Create leave request
	newLeaveRequest := database.LeaveRequest{
		UserID:         form.UserID,
		LeaveType:      form.LeaveType,
		StartDate:      startDate.Format("2006-01-02"),
		EndDate:        endDate.Format("2006-01-02"),
		Duration:       duration,
		Reason:         form.Reason,
		Status:         "pending",
		SubmittedBy:    submittedBy,
		IsAdminCreated: form.IsAdminCreated,
		Notes:          form.Notes,
	}

	err = c.db.Create(&newLeaveRequest).Error
	if err != nil {
		log.Error(err)
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Activity log
	var phone string
	if phoneVal, ok := claims["phone"].(string); ok {
		phone = phoneVal
	}
	database.AddActivity(
		phone,
		"Submit leave request for user: "+strconv.Itoa(form.UserID),
		ctx)

	ctx.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "message": "Success submit leave request", "data": newLeaveRequest})
}

// ListLeaveRequests list all leave requests with pagination
func (c *Cco) ListLeaveRequests(ctx *gin.Context) {
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "10"))
	search := ctx.Query("search")
	userId := ctx.Query("userId")
	status := ctx.Query("status")
	leaveType := ctx.Query("leaveType")

	offset := (page - 1) * limit

	query := c.db.Preload("User").Preload("Approver").Preload("Submitter")

	if search != "" {
		query = query.Joins("JOIN users ON users.id = leave_requests.user_id").
			Where("users.fullname LIKE ? OR users.username LIKE ?", "%"+search+"%", "%"+search+"%")
	}

	if userId != "" {
		query = query.Where("leave_requests.user_id = ?", userId)
	}

	if status != "" {
		query = query.Where("leave_requests.status = ?", status)
	}

	if leaveType != "" {
		query = query.Where("leave_requests.leave_type = ?", leaveType)
	}

	var total int64
	query.Model(&database.LeaveRequest{}).Count(&total)

	var leaveRequests []database.LeaveRequest
	err := query.Order("leave_requests.created_at DESC").
		Offset(offset).
		Limit(limit).
		Find(&leaveRequests).Error

	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	totalPages := int((total + int64(limit) - 1) / int64(limit))

	ctx.JSON(http.StatusOK, gin.H{
		"status": http.StatusOK,
		"data":   leaveRequests,
		"pagination": gin.H{
			"page":       page,
			"limit":      limit,
			"total":      total,
			"totalPages": totalPages,
		},
	})
}

// ViewLeaveRequest view single leave request
func (c *Cco) ViewLeaveRequest(ctx *gin.Context) {
	requestID := ctx.Param("id")

	var leaveRequest database.LeaveRequest
	err := c.db.Preload("User").Preload("Approver").Preload("Submitter").
		Where("id = ?", requestID).First(&leaveRequest).Error
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "Leave request not found"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "data": leaveRequest})
}

// ApproveLeaveRequest approve or reject leave request
func (c *Cco) ApproveLeaveRequest(ctx *gin.Context) {
	requestID := ctx.Param("id")
	var form leaveApprovalForm
	if err := ctx.ShouldBind(&form); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var leaveRequest database.LeaveRequest
	err := c.db.Where("id = ?", requestID).First(&leaveRequest).Error
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "Leave request not found"})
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
	approvedAt := time.Now().Format("2006-01-02 15:04:05")

	// Update leave request
	leaveRequest.Status = form.Status
	leaveRequest.ApprovedBy = &approvedBy
	leaveRequest.ApprovedAt = &approvedAt
	leaveRequest.RejectionReason = form.RejectionReason
	leaveRequest.Notes = form.Notes

	// Ensure date format is correct for database
	if startDate, err := time.Parse("2006-01-02T15:04:05Z", leaveRequest.StartDate); err == nil {
		leaveRequest.StartDate = startDate.Format("2006-01-02")
	}
	if endDate, err := time.Parse("2006-01-02T15:04:05Z", leaveRequest.EndDate); err == nil {
		leaveRequest.EndDate = endDate.Format("2006-01-02")
	}

	err = c.db.Save(&leaveRequest).Error
	if err != nil {
		log.Error(err)
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// If approved, update leave balance
	if form.Status == "approved" {
		c.updateLeaveBalance(leaveRequest.UserID, leaveRequest.LeaveType, leaveRequest.Duration)
	}

	// Activity log
	var phone string
	if phoneVal, ok := claims["phone"].(string); ok {
		phone = phoneVal
	}
	database.AddActivity(
		phone,
		"Approve leave request: "+requestID+" - Status: "+form.Status,
		ctx)

	ctx.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "message": "Success update leave request status"})
}

// GetLeaveBalance get leave balance for user
func (c *Cco) GetLeaveBalance(ctx *gin.Context) {
	userID := ctx.Param("userId")
	year := ctx.Query("year")
	if year == "" {
		year = strconv.Itoa(time.Now().Year())
	}

	var leaveBalance database.LeaveBalance
	err := c.db.Preload("User").
		Where("user_id = ? AND year = ?", userID, year).
		First(&leaveBalance).Error

	if err != nil {
		// Create new balance if not exists
		yearInt, _ := strconv.Atoi(year)
		userIDInt, _ := strconv.Atoi(userID)
		leaveBalance = database.LeaveBalance{
			UserID:         userIDInt,
			Year:           yearInt,
			TotalLeave:     12, // Default 12 days per year
			UsedLeave:      0,
			RemainingLeave: 12,
			SickLeave:      0,
			OtherLeave:     0,
		}
		c.db.Create(&leaveBalance)
	}

	ctx.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "data": leaveBalance})
}

// UpdateLeaveBalance update leave balance
func (c *Cco) UpdateLeaveBalance(ctx *gin.Context) {
	var form leaveBalanceForm
	if err := ctx.ShouldBind(&form); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var leaveBalance database.LeaveBalance
	err := c.db.Where("user_id = ? AND year = ?", form.UserID, form.Year).First(&leaveBalance).Error

	if err != nil {
		// Create new balance
		leaveBalance = database.LeaveBalance{
			UserID:         form.UserID,
			Year:           form.Year,
			TotalLeave:     form.TotalLeave,
			UsedLeave:      form.UsedLeave,
			RemainingLeave: form.RemainingLeave,
			SickLeave:      form.SickLeave,
			OtherLeave:     form.OtherLeave,
		}
		err = c.db.Create(&leaveBalance).Error
	} else {
		// Update existing balance
		leaveBalance.TotalLeave = form.TotalLeave
		leaveBalance.UsedLeave = form.UsedLeave
		leaveBalance.RemainingLeave = form.RemainingLeave
		leaveBalance.SickLeave = form.SickLeave
		leaveBalance.OtherLeave = form.OtherLeave
		err = c.db.Save(&leaveBalance).Error
	}

	if err != nil {
		log.Error(err)
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Activity log
	claims := jwt.ExtractClaims(ctx)
	var phone string
	if phoneVal, ok := claims["phone"].(string); ok {
		phone = phoneVal
	}
	database.AddActivity(
		phone,
		"Update leave balance for user: "+strconv.Itoa(form.UserID),
		ctx)

	ctx.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "message": "Success update leave balance"})
}

// GetLeaveSummary get leave summary for dashboard
func (c *Cco) GetLeaveSummary(ctx *gin.Context) {
	// Get total submissions
	var totalSubmissions int64
	c.db.Model(&database.LeaveRequest{}).Count(&totalSubmissions)

	// Get pending approvals
	var pendingApprovals int64
	c.db.Model(&database.LeaveRequest{}).Where("status = ?", "pending").Count(&pendingApprovals)

	// Get approved
	var approved int64
	c.db.Model(&database.LeaveRequest{}).Where("status = ?", "approved").Count(&approved)

	// Get rejected
	var rejected int64
	c.db.Model(&database.LeaveRequest{}).Where("status = ?", "rejected").Count(&rejected)

	// Get total remaining leave (sum of all users)
	var totalRemainingLeave int64
	c.db.Model(&database.LeaveBalance{}).Select("SUM(remaining_leave)").Scan(&totalRemainingLeave)

	summary := gin.H{
		"totalSubmissions":    totalSubmissions,
		"pendingApprovals":    pendingApprovals,
		"approved":            approved,
		"rejected":            rejected,
		"totalRemainingLeave": totalRemainingLeave,
	}

	ctx.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "data": summary})
}

// DeleteLeaveRequest delete leave request
func (c *Cco) DeleteLeaveRequest(ctx *gin.Context) {
	requestID := ctx.Param("id")

	err := c.db.Where("id = ?", requestID).Delete(&database.LeaveRequest{}).Error
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Activity log
	claims := jwt.ExtractClaims(ctx)
	var phone string
	if phoneVal, ok := claims["phone"].(string); ok {
		phone = phoneVal
	}
	database.AddActivity(
		phone,
		"Delete leave request: "+requestID,
		ctx)

	ctx.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "message": "Success delete leave request"})
}

// updateLeaveBalance helper function to update leave balance
func (c *Cco) updateLeaveBalance(userID int, leaveType string, duration int) {
	year := time.Now().Year()
	var leaveBalance database.LeaveBalance
	err := c.db.Where("user_id = ? AND year = ?", userID, year).First(&leaveBalance).Error

	if err != nil {
		// Create new balance if not exists
		leaveBalance = database.LeaveBalance{
			UserID:         userID,
			Year:           year,
			TotalLeave:     12, // Default 12 days per year
			UsedLeave:      duration,
			RemainingLeave: 12 - duration,
		}
		if leaveType == "sakit" {
			leaveBalance.SickLeave = duration
		} else {
			leaveBalance.OtherLeave = duration
		}
		c.db.Create(&leaveBalance)
	} else {
		// Update existing balance
		leaveBalance.UsedLeave += duration
		leaveBalance.RemainingLeave -= duration
		if leaveType == "sakit" {
			leaveBalance.SickLeave += duration
		} else {
			leaveBalance.OtherLeave += duration
		}
		c.db.Save(&leaveBalance)
	}
}
