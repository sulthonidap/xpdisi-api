package cco

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	jwt "github.com/appleboy/gin-jwt/v2"
	"github.com/gin-gonic/gin"
	"xpdisi.id/api/database"
	log "xpdisi.id/api/log"
)

type ccoPayrollRangeForm struct {
	ID         *int   `json:"id"`
	UserID     int    `json:"userID" binding:"required"`
	MitraID    int    `json:"mitraID" binding:"required"`
	RangeStart string `json:"rangeStart" binding:"required"` // Format: YYYY-MM-DD
	RangeEnd   string `json:"rangeEnd" binding:"required"`   // Format: YYYY-MM-DD
	Notes      string `json:"notes"`
}

type mitraPayrollConfigForm struct {
	ID                       *int    `json:"id"`
	MitraID                  int     `json:"mitraID" binding:"required"`
	Gapok                    float64 `json:"gapok" binding:"required"`
	CommissionPerTransaction float64 `json:"commissionPerTransaction"`
	BonusPerTransaction      float64 `json:"bonusPerTransaction"`
	AttendanceIncentive      float64 `json:"attendanceIncentive"`
	OvertimeIncentive        float64 `json:"overtimeIncentive"`
	InternetIncentive        float64 `json:"internetIncentive"`
	ParkingSubsidy           float64 `json:"parkingSubsidy"`
	DeliveryBonus            float64 `json:"deliveryBonus"`
	IsActive                 bool    `json:"isActive"`
}

// parseFlexibleDate parses date string supporting both YYYY-MM-DD and ISO datetime formats
func parseFlexibleDate(dateStr string) (time.Time, error) {
	// Try parsing as ISO datetime first
	if t, err := time.Parse("2006-01-02T15:04:05Z", dateStr); err == nil {
		return t, nil
	}

	// Try parsing as ISO datetime with timezone offset
	if t, err := time.Parse("2006-01-02T15:04:05-07:00", dateStr); err == nil {
		return t, nil
	}

	// Try parsing as date only
	if t, err := time.Parse("2006-01-02", dateStr); err == nil {
		return t, nil
	}

	// Try parsing as date with time
	if t, err := time.Parse("2006-01-02 15:04:05", dateStr); err == nil {
		return t, nil
	}

	return time.Time{}, errors.New("unable to parse date: " + dateStr)
}

// generateDateRange generates a slice of date strings for the given range
func generateDateRange(startDate, endDate time.Time) []string {
	var dates []string
	for d := startDate; !d.After(endDate); d = d.AddDate(0, 0, 1) {
		dates = append(dates, d.Format("2006-01-02"))
	}
	return dates
}

// getTransactionCounts batch fetch transaction counts for all dates
func (c *Cco) getTransactionCounts(mitraID int, dates []string) map[string]int64 {
	transactionCounts := make(map[string]int64)

	// Initialize all dates with 0
	for _, date := range dates {
		transactionCounts[date] = 0
	}

	// Get start and end date for range query
	if len(dates) == 0 {
		return transactionCounts
	}

	startDate := dates[0] + " 00:00:00"
	// Fix endDate: use next day 00:00:00 instead of 23:59:59
	endDate := dates[len(dates)-1] + " 00:00:00"

	// Parse endDate and add 1 day
	endDateParsed, err := time.Parse("2006-01-02 15:04:05", endDate)
	if err == nil {
		endDateParsed = endDateParsed.AddDate(0, 0, 1)
		endDate = endDateParsed.Format("2006-01-02 15:04:05")
	}

	// Use DATE_FORMAT to ensure consistent YYYY-MM-DD format
	var results []struct {
		Tanggal    string `gorm:"column:tanggal"`
		TotalOrder int64  `gorm:"column:total_order"`
	}

	c.db.Raw(`
		SELECT DATE_FORMAT(created_at, '%Y-%m-%d') AS tanggal, COUNT(*) AS total_order
		FROM orders
		WHERE mitra_id = ? AND status != 'canceled' AND created_at >= ? AND created_at < ?
		GROUP BY DATE_FORMAT(created_at, '%Y-%m-%d')
		ORDER BY tanggal
	`, mitraID, startDate, endDate).Scan(&results)

	// Map results - now tanggal should match dates[] format
	for _, result := range results {
		transactionCounts[result.Tanggal] = result.TotalOrder
	}

	return transactionCounts
}

// getPresences batch fetch presences for all dates
func (c *Cco) getPresences(userID int, dates []string) map[string]database.Presence {
	presences := make(map[string]database.Presence)

	if len(dates) == 0 {
		return presences
	}

	// Get start and end date for range query
	startDate := dates[0]
	endDate := dates[len(dates)-1]

	var presenceList []database.Presence
	c.db.Where("user_id = ? AND DATE(created_at) >= ? AND DATE(created_at) <= ?", userID, startDate, endDate).Find(&presenceList)

	for _, presence := range presenceList {
		dateStr := presence.CreatedAt.Format("2006-01-02")
		presences[dateStr] = presence
	}

	return presences
}

// getLeaveRequests batch fetch leave requests for date range
func (c *Cco) getLeaveRequests(userID int, startDate, endDate time.Time) map[string]database.LeaveRequest {
	leaveRequests := make(map[string]database.LeaveRequest)

	var requests []database.LeaveRequest
	c.db.Where("user_id = ? AND start_date <= ? AND end_date >= ? AND status = ?",
		userID, endDate.Format("2006-01-02"), startDate.Format("2006-01-02"), "approved").Find(&requests)

	// Generate all dates in range and check which ones have leave
	for d := startDate; !d.After(endDate); d = d.AddDate(0, 0, 1) {
		dateStr := d.Format("2006-01-02")
		for _, request := range requests {
			// Parse with flexible date format (same as parseFlexibleDate)
			reqStart, err := parseFlexibleDate(request.StartDate)
			if err != nil {
				continue
			}
			reqEnd, err := parseFlexibleDate(request.EndDate)
			if err != nil {
				continue
			}

			if (d.Equal(reqStart) || d.After(reqStart)) && (d.Equal(reqEnd) || d.Before(reqEnd)) {
				leaveRequests[dateStr] = request
				break
			}
		}
	}

	return leaveRequests
}

// getOvertimeRequests batch fetch approved overtime requests for date range
func (c *Cco) getOvertimeRequests(userID int, dates []string) map[string]database.OvertimeRequest {
	overtimeRequests := make(map[string]database.OvertimeRequest)

	if len(dates) == 0 {
		return overtimeRequests
	}

	// Get start and end date for range query
	startDate := dates[0]
	endDate := dates[len(dates)-1]

	// Get all approved overtime requests in range
	var requests []database.OvertimeRequest
	c.db.Where("user_id = ? AND status = ? AND date >= ? AND date <= ?",
		userID, "approved", startDate, endDate).Find(&requests)

	// Map overtime requests to dates (exact match like current logic)
	for _, request := range requests {
		// Normalize date format to YYYY-MM-DD for consistent mapping
		normalizedDate := request.Date
		if parsedDate, err := time.Parse("2006-01-02T15:04:05Z", request.Date); err == nil {
			normalizedDate = parsedDate.Format("2006-01-02")
		} else if parsedDate, err := time.Parse("2006-01-02T15:04:05-07:00", request.Date); err == nil {
			normalizedDate = parsedDate.Format("2006-01-02")
		} else if parsedDate, err := time.Parse("2006-01-02 15:04:05", request.Date); err == nil {
			normalizedDate = parsedDate.Format("2006-01-02")
		}

		overtimeRequests[normalizedDate] = request
	}

	return overtimeRequests
}

// AddMitraPayrollConfig add/update mitra payroll configuration
func (c *Cco) AddMitraPayrollConfig(ctx *gin.Context) {
	var form mitraPayrollConfigForm
	if err := ctx.ShouldBind(&form); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var err error
	var ops string
	if form.ID != nil {
		// Edit mode
		ops = "Update mitra payroll config: " + strconv.Itoa(*form.ID)

		var config database.MitraPayrollConfig
		c.db.First(&config, form.ID)

		config.MitraID = form.MitraID
		config.Gapok = form.Gapok
		config.CommissionPerTransaction = form.CommissionPerTransaction
		config.BonusPerTransaction = form.BonusPerTransaction
		config.AttendanceIncentive = form.AttendanceIncentive
		config.OvertimeIncentive = form.OvertimeIncentive
		config.InternetIncentive = form.InternetIncentive
		config.ParkingSubsidy = form.ParkingSubsidy
		config.DeliveryBonus = form.DeliveryBonus
		config.IsActive = form.IsActive

		err = c.db.Save(&config).Error

	} else {
		// Insert mode
		ops = "Add new mitra payroll config"
		newConfig := database.MitraPayrollConfig{
			MitraID:                  form.MitraID,
			Gapok:                    form.Gapok,
			CommissionPerTransaction: form.CommissionPerTransaction,
			BonusPerTransaction:      form.BonusPerTransaction,
			AttendanceIncentive:      form.AttendanceIncentive,
			OvertimeIncentive:        form.OvertimeIncentive,
			InternetIncentive:        form.InternetIncentive,
			ParkingSubsidy:           form.ParkingSubsidy,
			DeliveryBonus:            form.DeliveryBonus,
			IsActive:                 form.IsActive,
		}
		err = c.db.Create(&newConfig).Error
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

	ctx.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "message": "Success add mitra payroll config"})
}

// ListMitraPayrollConfig list mitra payroll configurations
func (c *Cco) ListMitraPayrollConfig(ctx *gin.Context) {
	var configs []database.MitraPayrollConfig
	err := c.db.
		Preload("Mitra").
		Where("is_active = ?", true).
		Order("created_at DESC").
		Find(&configs).Error
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "data": configs})
}

// ViewMitraPayrollConfig view single mitra payroll configuration
func (c *Cco) ViewMitraPayrollConfig(ctx *gin.Context) {
	configID := ctx.Param("id")

	var config database.MitraPayrollConfig
	err := c.db.Preload("Mitra").Where("id = ?", configID).First(&config).Error
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "Mitra payroll config not found"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"status": http.StatusOK,
		"data":   config,
	})
}

// AddCcoPayrollRange add new CCO payroll range
func (c *Cco) AddCcoPayrollRange(ctx *gin.Context) {
	var form ccoPayrollRangeForm
	if err := ctx.ShouldBind(&form); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Validate date format (support both YYYY-MM-DD and ISO datetime)
	_, err := parseFlexibleDate(form.RangeStart)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid range start date format. Use YYYY-MM-DD or ISO datetime"})
		return
	}

	_, err = parseFlexibleDate(form.RangeEnd)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid range end date format. Use YYYY-MM-DD or ISO datetime"})
		return
	}

	// Check for overlapping ranges for the same user
	var existingRange database.CcoPayrollRange
	err = c.db.Where("user_id = ? AND ((range_start <= ? AND range_end >= ?) OR (range_start <= ? AND range_end >= ?))",
		form.UserID, form.RangeStart, form.RangeStart, form.RangeEnd, form.RangeEnd).
		First(&existingRange).Error
	if err == nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Range overlaps with existing payroll range"})
		return
	}

	// Get mitra payroll config
	var config database.MitraPayrollConfig
	err = c.db.Where("mitra_id = ? AND is_active = ?", form.MitraID, true).First(&config).Error
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Mitra payroll config not found"})
		return
	}

	// Parse and format dates to YYYY-MM-DD
	startDate, _ := parseFlexibleDate(form.RangeStart)
	endDate, _ := parseFlexibleDate(form.RangeEnd)

	// Create payroll range
	newPayrollRange := database.CcoPayrollRange{
		UserID:     form.UserID,
		MitraID:    form.MitraID,
		RangeStart: startDate.Format("2006-01-02"),
		RangeEnd:   endDate.Format("2006-01-02"),
		Gapok:      config.Gapok,
		Status:     "draft",
		Notes:      form.Notes,
	}

	err = c.db.Create(&newPayrollRange).Error
	if err != nil {
		log.Error(err)
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Activity log
	claims := jwt.ExtractClaims(ctx)
	database.AddActivity(
		claims["phone"].(string),
		"Add new CCO payroll range",
		ctx)

	ctx.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "message": "Success add CCO payroll range", "data": newPayrollRange})
}

// CalculateCcoPayrollRange calculate payroll for range
func (c *Cco) CalculateCcoPayrollRange(ctx *gin.Context) {
	rangeID := ctx.Param("id")

	// Set longer timeout for calculation
	ctx.Header("X-Content-Type-Options", "nosniff")
	ctx.Header("Cache-Control", "no-cache")

	var payrollRange database.CcoPayrollRange
	err := c.db.Preload("User").Preload("Mitra").Where("id = ?", rangeID).First(&payrollRange).Error
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "Payroll range not found"})
		return
	}

	// Get mitra payroll config
	var config database.MitraPayrollConfig
	err = c.db.Where("mitra_id = ? AND is_active = ?", payrollRange.MitraID, true).First(&config).Error
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Mitra payroll config not found"})
		return
	}

	// Debug: Log config values
	log.Info("==========================================")
	log.Info("Payroll Config Values:")
	log.Info("CommissionPerTransaction: " + strconv.FormatFloat(config.CommissionPerTransaction, 'f', 2, 64))
	log.Info("BonusPerTransaction: " + strconv.FormatFloat(config.BonusPerTransaction, 'f', 2, 64))
	log.Info("AttendanceIncentive: " + strconv.FormatFloat(config.AttendanceIncentive, 'f', 2, 64))
	log.Info("OvertimeIncentive: " + strconv.FormatFloat(config.OvertimeIncentive, 'f', 2, 64))
	log.Info("==========================================")

	// Calculate daily data and totals
	log.Info("==========================================")
	log.Info("Starting payroll calculation for range: " + rangeID)
	log.Info("==========================================")
	dailyData, totals, err := c.calculatePayrollData(payrollRange, config)
	if err != nil {
		log.Error("Payroll calculation failed: " + err.Error())
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	log.Info("==========================================")
	log.Info("Payroll calculation completed for range: " + rangeID)
	log.Info("==========================================")

	// Parse and format dates to YYYY-MM-DD before update
	startDate, _ := parseFlexibleDate(payrollRange.RangeStart)
	endDate, _ := parseFlexibleDate(payrollRange.RangeEnd)

	// Update payroll range with calculated totals
	payrollRange.RangeStart = startDate.Format("2006-01-02")
	payrollRange.RangeEnd = endDate.Format("2006-01-02")
	payrollRange.TotalTransactions = totals.TotalTransactions
	payrollRange.TotalWorkDays = totals.TotalWorkDays
	payrollRange.TotalWorkHours = totals.TotalWorkHours
	payrollRange.TotalOvertimeHours = totals.TotalOvertimeHours
	payrollRange.CommissionIncome = totals.CommissionIncome
	payrollRange.BonusIncome = totals.BonusIncome
	payrollRange.AttendanceIncome = totals.AttendanceIncome
	payrollRange.OvertimeIncome = totals.OvertimeIncome
	payrollRange.InternetIncome = config.InternetIncentive
	payrollRange.ParkingIncome = config.ParkingSubsidy
	payrollRange.DeliveryIncome = config.DeliveryBonus
	payrollRange.TotalIncome = totals.TotalIncome
	payrollRange.TotalDeduction = totals.TotalDeduction
	payrollRange.TakeHomePay = totals.TakeHomePay
	payrollRange.Status = "calculated"

	err = c.db.Save(&payrollRange).Error
	if err != nil {
		log.Error(err)
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Save daily data
	for _, daily := range dailyData {
		daily.PayrollRangeID = int(payrollRange.ID)
		c.db.Create(&daily)
	}

	// Activity log
	claims := jwt.ExtractClaims(ctx)
	database.AddActivity(
		claims["phone"].(string),
		"Calculate CCO payroll range: "+rangeID,
		ctx)

	ctx.JSON(http.StatusOK, gin.H{
		"status":  http.StatusOK,
		"message": "Success calculate CCO payroll range",
		"data": gin.H{
			"payrollRange":       payrollRange,
			"dailyData":          dailyData,
			"mitraPayrollConfig": config,
		},
	})
}

// ListCcoPayrollRange list CCO payroll ranges
func (c *Cco) ListCcoPayrollRange(ctx *gin.Context) {
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "10"))
	search := ctx.Query("search")
	userId := ctx.Query("userId")
	status := ctx.Query("status")

	offset := (page - 1) * limit

	query := c.db.Preload("User").Preload("Mitra")

	if search != "" {
		query = query.Joins("JOIN users ON users.id = cco_payroll_ranges.user_id").
			Where("users.fullname LIKE ? OR users.username LIKE ?", "%"+search+"%", "%"+search+"%")
	}

	if userId != "" {
		query = query.Where("cco_payroll_ranges.user_id = ?", userId)
	}

	if status != "" {
		query = query.Where("cco_payroll_ranges.status = ?", status)
	}

	var total int64
	query.Model(&database.CcoPayrollRange{}).Count(&total)

	var ranges []database.CcoPayrollRange
	err := query.Order("cco_payroll_ranges.created_at DESC").
		Offset(offset).
		Limit(limit).
		Find(&ranges).Error

	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	totalPages := int((total + int64(limit) - 1) / int64(limit))

	ctx.JSON(http.StatusOK, gin.H{
		"status": http.StatusOK,
		"data":   ranges,
		"pagination": gin.H{
			"page":       page,
			"limit":      limit,
			"total":      total,
			"totalPages": totalPages,
		},
	})
}

// ViewCcoPayrollRange view single CCO payroll range with daily data
func (c *Cco) ViewCcoPayrollRange(ctx *gin.Context) {
	rangeID := ctx.Param("id")

	var payrollRange database.CcoPayrollRange
	err := c.db.Preload("User").Preload("Mitra").Where("id = ?", rangeID).First(&payrollRange).Error
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "Payroll range not found"})
		return
	}

	var dailyData []database.CcoPayrollDaily
	err = c.db.Where("payroll_range_id = ?", rangeID).Order("date ASC").Find(&dailyData).Error
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Get mitra payroll config
	var config database.MitraPayrollConfig
	err = c.db.Preload("Mitra").Where("mitra_id = ? AND is_active = ?", payrollRange.MitraID, true).First(&config).Error
	if err != nil {
		// If config not found, return without config data
		ctx.JSON(http.StatusOK, gin.H{
			"status": http.StatusOK,
			"data": gin.H{
				"payrollRange":       payrollRange,
				"dailyData":          dailyData,
				"mitraPayrollConfig": nil,
			},
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"status": http.StatusOK,
		"data": gin.H{
			"payrollRange":       payrollRange,
			"dailyData":          dailyData,
			"mitraPayrollConfig": config,
		},
	})
}

// DeleteCcoPayrollRange delete CCO payroll range
func (c *Cco) DeleteCcoPayrollRange(ctx *gin.Context) {
	rangeID := ctx.Param("id")

	// Delete daily data first
	c.db.Where("payroll_range_id = ?", rangeID).Delete(&database.CcoPayrollDaily{})

	// Delete payroll range
	err := c.db.Where("id = ?", rangeID).Delete(&database.CcoPayrollRange{}).Error
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Activity log
	claims := jwt.ExtractClaims(ctx)
	database.AddActivity(
		claims["phone"].(string),
		"Delete CCO payroll range: "+rangeID,
		ctx)

	ctx.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "message": "Success delete CCO payroll range"})
}

// PreviewCcoPayrollRange preview daily data without calculation
func (c *Cco) PreviewCcoPayrollRange(ctx *gin.Context) {
	rangeID := ctx.Param("id")

	var payrollRange database.CcoPayrollRange
	err := c.db.Preload("User").Preload("Mitra").Where("id = ?", rangeID).First(&payrollRange).Error
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "Payroll range not found"})
		return
	}

	// Get daily preview data
	dailyPreview, err := c.getDailyPreviewData(payrollRange)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"status": http.StatusOK,
		"data": gin.H{
			"payrollRange": payrollRange,
			"dailyPreview": dailyPreview,
		},
	})
}

// DailyPreviewData struct for preview data
type DailyPreviewData struct {
	Date             string  `json:"date"`
	DayName          string  `json:"dayName"`
	TransactionCount int64   `json:"transactionCount"`
	IsHoliday        bool    `json:"isHoliday"`
	IsLeave          bool    `json:"isLeave"`
	LeaveType        string  `json:"leaveType"`
	WorkStartTime    string  `json:"workStartTime"`
	WorkEndTime      string  `json:"workEndTime"`
	WorkDuration     float64 `json:"workDuration"`
	OvertimeHours    float64 `json:"overtimeHours"`
	Notes            string  `json:"notes"`
}

// getDailyPreviewData gets daily data for preview without calculation
func (c *Cco) getDailyPreviewData(payrollRange database.CcoPayrollRange) ([]DailyPreviewData, error) {
	var dailyPreview []DailyPreviewData

	// Parse date range
	startDate, err := parseFlexibleDate(payrollRange.RangeStart)
	if err != nil {
		return nil, err
	}

	endDate, err := parseFlexibleDate(payrollRange.RangeEnd)
	if err != nil {
		return nil, err
	}

	// Pre-fetch all data to avoid N+1 queries
	dateRange := generateDateRange(startDate, endDate)

	// Batch fetch transactions
	transactionCounts := c.getTransactionCounts(payrollRange.MitraID, dateRange)

	// Batch fetch presences
	presences := c.getPresences(payrollRange.UserID, dateRange)

	// Batch fetch leave requests
	leaveRequests := c.getLeaveRequests(payrollRange.UserID, startDate, endDate)

	// COMMENT: Get approved overtime requests for this user in date range
	overtimeRequests := c.getOvertimeRequests(payrollRange.UserID, dateRange)

	// Generate daily preview data
	for d := startDate; !d.After(endDate); d = d.AddDate(0, 0, 1) {
		dateStr := d.Format("2006-01-02")
		dayName := d.Format("Monday")

		// Check if it's holiday (Sunday)
		isHoliday := d.Weekday() == time.Sunday

		// Get transaction count for this date
		transactionCount := transactionCounts[dateStr]

		// Get work hours from presence
		var workStartTime, workEndTime string
		var workDuration, overtimeHours float64

		// Get presence data for work start/end time and duration (without overtime calculation)
		if presence, exists := presences[dateStr]; exists && presence.TimeStart != nil && presence.TimeEnd != nil {
			workStartTime = presence.TimeStart.Format("15:04")
			workEndTime = presence.TimeEnd.Format("15:04")
			workDuration = presence.TimeEnd.Sub(*presence.TimeStart).Hours()
			// No automatic overtime calculation - only use manual overtime requests
		} else if presence, exists := presences[dateStr]; exists && presence.TimeStart != nil {
			// Handle case where CCO forgot to check out but still worked
			workStartTime = presence.TimeStart.Format("15:04")
			workEndTime = ""
			workDuration = 0 // Will be calculated based on manual overtime if needed
		}

		// Use ONLY manual overtime data - no automatic calculation from presence
		if overtimeRequest, exists := overtimeRequests[dateStr]; exists {
			overtimeHours = overtimeRequest.Duration
		} else {
			overtimeHours = 0 // Default to 0 if no manual overtime request
		}

		// Check if user is on leave for this date
		var isLeave bool
		var leaveType string
		if leaveRequest, exists := leaveRequests[dateStr]; exists {
			isLeave = true
			leaveType = leaveRequest.LeaveType
		}

		// Create daily preview record
		daily := DailyPreviewData{
			Date:             dateStr,
			DayName:          dayName,
			TransactionCount: transactionCount,
			IsHoliday:        isHoliday,
			IsLeave:          isLeave,
			LeaveType:        leaveType,
			WorkStartTime:    workStartTime,
			WorkEndTime:      workEndTime,
			WorkDuration:     workDuration,
			OvertimeHours:    overtimeHours,
			Notes:            leaveType, // Store leave type in notes
		}

		dailyPreview = append(dailyPreview, daily)
	}

	return dailyPreview, nil
}

// PayrollTotals struct for calculation results
type PayrollTotals struct {
	TotalTransactions  int
	TotalWorkDays      int
	TotalWorkHours     float64
	TotalOvertimeHours float64
	CommissionIncome   float64
	BonusIncome        float64
	AttendanceIncome   float64
	OvertimeIncome     float64
	TotalIncome        float64
	TotalDeduction     float64
	TakeHomePay        float64
}

// calculatePayrollData calculates payroll data for the given range
func (c *Cco) calculatePayrollData(payrollRange database.CcoPayrollRange, config database.MitraPayrollConfig) ([]database.CcoPayrollDaily, PayrollTotals, error) {
	var dailyData []database.CcoPayrollDaily
	var totals PayrollTotals

	// Parse date range (support both YYYY-MM-DD and ISO datetime)
	startDate, err := parseFlexibleDate(payrollRange.RangeStart)
	if err != nil {
		return nil, totals, err
	}

	endDate, err := parseFlexibleDate(payrollRange.RangeEnd)
	if err != nil {
		return nil, totals, err
	}

	// Pre-fetch all data to avoid N+1 queries
	dateRange := generateDateRange(startDate, endDate)

	// Batch fetch transactions
	transactionCounts := c.getTransactionCounts(payrollRange.MitraID, dateRange)

	// Calculate TOTAL transactions in range for commission/bonus calculation
	var totalTransactionsInRange int64
	for _, count := range transactionCounts {
		totalTransactionsInRange += count
	}

	log.Info("Total transactions in range: " + strconv.FormatInt(totalTransactionsInRange, 10))

	// Calculate commission and bonus based on TOTAL transactions in range
	var totalCommissionIncome, totalBonusIncome float64
	if totalTransactionsInRange <= 1000 {
		// Jika total transaksi <= 1000: semua pakai CommissionPerTransaction
		totalCommissionIncome = float64(totalTransactionsInRange) * config.CommissionPerTransaction
		totalBonusIncome = 0
		log.Info("=== TOTAL RANGE | Transaksi: " + strconv.FormatInt(totalTransactionsInRange, 10) + " | Commission: " + strconv.FormatFloat(totalCommissionIncome, 'f', 2, 64) + " | Bonus: 0 ===")
	} else {
		// Jika total transaksi > 1000: 1000 pakai CommissionPerTransaction, sisanya pakai BonusPerTransaction
		totalCommissionIncome = 1000 * config.CommissionPerTransaction
		totalBonusIncome = float64(totalTransactionsInRange-1000) * config.BonusPerTransaction
		log.Info("=== TOTAL RANGE | Transaksi: " + strconv.FormatInt(totalTransactionsInRange, 10) + " | Commission: " + strconv.FormatFloat(totalCommissionIncome, 'f', 2, 64) + " | Bonus: " + strconv.FormatFloat(totalBonusIncome, 'f', 2, 64) + " | Sisa: " + strconv.FormatInt(totalTransactionsInRange-1000, 10) + " ===")
	}

	// Batch fetch presences
	presences := c.getPresences(payrollRange.UserID, dateRange)

	// Batch fetch leave requests
	leaveRequests := c.getLeaveRequests(payrollRange.UserID, startDate, endDate)

	// COMMENT: Get approved overtime requests for this user in date range
	overtimeRequests := c.getOvertimeRequests(payrollRange.UserID, dateRange)

	// Generate daily data for the range
	for d := startDate; !d.After(endDate); d = d.AddDate(0, 0, 1) {
		dateStr := d.Format("2006-01-02")
		dayName := d.Format("Monday")

		// Check if it's holiday (Sunday)
		isHoliday := d.Weekday() == time.Sunday

		// Get transaction count for this date (from pre-fetched data)
		transactionCount := transactionCounts[dateStr]

		// Get work hours from presence (from pre-fetched data)
		var workStartTime, workEndTime string
		var workDuration, overtimeHours float64

		// Get presence data for work start/end time and duration (without overtime calculation)
		if presence, exists := presences[dateStr]; exists && presence.TimeStart != nil && presence.TimeEnd != nil {
			workStartTime = presence.TimeStart.Format("15:04")
			workEndTime = presence.TimeEnd.Format("15:04")
			workDuration = presence.TimeEnd.Sub(*presence.TimeStart).Hours()
			// No automatic overtime calculation - only use manual overtime requests
		} else if presence, exists := presences[dateStr]; exists && presence.TimeStart != nil {
			// Handle case where CCO forgot to check out but still worked
			workStartTime = presence.TimeStart.Format("15:04")
			workEndTime = ""
			workDuration = 0 // Will be calculated based on manual overtime if needed
		}

		// Use ONLY manual overtime data - no automatic calculation from presence
		if overtimeRequest, exists := overtimeRequests[dateStr]; exists {
			overtimeHours = overtimeRequest.Duration
		} else {
			overtimeHours = 0 // Default to 0 if no manual overtime request
		}

		// Check if user is on leave for this date (from pre-fetched data)
		var isLeave bool
		var leaveType string
		if leaveRequest, exists := leaveRequests[dateStr]; exists {
			isLeave = true
			leaveType = leaveRequest.LeaveType
		}

		// Daily income calculation - NO commission/bonus here (calculated at range level)
		var commissionIncome, bonusIncome float64
		// Commission and bonus are calculated at range level, not daily
		commissionIncome = 0
		bonusIncome = 0
		attendanceIncome := 0.0

		// MODIFIED LOGIC: Attendance income based on leave status and presence.TimeStart (even without TimeEnd)
		// This handles cases where CCO forgot to check out (no TimeEnd) but still worked
		if !isHoliday && !isLeave && workStartTime != "" {
			attendanceIncome = config.AttendanceIncentive
		} else if isLeave && leaveType == "sakit" {
			// Sick leave still gets attendance income
			attendanceIncome = config.AttendanceIncentive
		}

		// Calculate overtime income with special rules
		var overtimeIncome float64
		if overtimeHours <= 0 {
			overtimeIncome = 0
		} else if overtimeHours == 1 {
			// 1 jam: (insentif lembur per jam × 1)
			overtimeIncome = config.OvertimeIncentive
		} else {
			// 2+ jam: (insentif lembur per jam × jam) + 2.500 (bonus sekali saja)
			baseIncome := config.OvertimeIncentive * overtimeHours
			bonusIncome := 2500.0 // Bonus 2.500 hanya sekali untuk 2+ jam
			overtimeIncome = baseIncome + bonusIncome
		}
		dailyIncome := commissionIncome + bonusIncome + attendanceIncome + overtimeIncome

		// Create daily record
		daily := database.CcoPayrollDaily{
			UserID:           payrollRange.UserID,
			Date:             dateStr,
			DayName:          dayName,
			IsHoliday:        isHoliday,
			IsLeave:          isLeave,
			TransactionCount: int(transactionCount),
			WorkStartTime:    workStartTime,
			WorkEndTime:      workEndTime,
			WorkDuration:     workDuration,
			OvertimeHours:    overtimeHours,
			CommissionIncome: commissionIncome,
			BonusIncome:      bonusIncome,
			AttendanceIncome: attendanceIncome,
			OvertimeIncome:   overtimeIncome,
			DailyIncome:      dailyIncome,
			Notes:            leaveType, // Store leave type in notes
		}

		dailyData = append(dailyData, daily)

		// Add to totals
		totals.TotalTransactions += int(transactionCount)
		// MODIFIED LOGIC: Count work day if not holiday AND has presence.TimeStart (even without TimeEnd)
		// This handles cases where CCO forgot to check out (no TimeEnd) but still worked
		if !isHoliday && workStartTime != "" {
			totals.TotalWorkDays++
		}
		totals.TotalWorkHours += workDuration
		totals.TotalOvertimeHours += overtimeHours
		// Commission and bonus are calculated at range level, not daily
		totals.AttendanceIncome += attendanceIncome
		totals.OvertimeIncome += overtimeIncome
	}

	// Set commission and bonus from range-level calculation
	totals.CommissionIncome = totalCommissionIncome
	totals.BonusIncome = totalBonusIncome

	// Calculate final totals
	totals.TotalIncome = payrollRange.Gapok + totals.CommissionIncome + totals.BonusIncome +
		totals.AttendanceIncome + totals.OvertimeIncome + config.InternetIncentive +
		config.ParkingSubsidy + config.DeliveryBonus
	totals.TotalDeduction = 0 // TODO: implement deduction logic
	totals.TakeHomePay = totals.TotalIncome - totals.TotalDeduction

	return dailyData, totals, nil
}
