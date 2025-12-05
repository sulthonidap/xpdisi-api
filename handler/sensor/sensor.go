package sensor

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
	"xpdisi.id/api/database"
	log "xpdisi.id/api/log"
)

type Sensor struct {
	redis *redis.Client
	db    *gorm.DB
}

func NewSensor(redis *redis.Client, db *gorm.DB) *Sensor {
	return &Sensor{
		redis: redis,
		db:    db,
	}
}

// SensorDataRequest represents the simple request payload for sensor data
type SensorDataRequest struct {
	DeviceID    string  `json:"device_id" binding:"required"`
	Temperature float64 `json:"temperature" binding:"required"`
	Humidity    float64 `json:"humidity" binding:"required"`
	Timestamp   string  `json:"timestamp"`
}

// SubmitSensorData receives simple sensor data from IoT devices
func (s *Sensor) SubmitSensorData(c *gin.Context) {
	var req SensorDataRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  http.StatusBadRequest,
			"message": "Invalid request format: " + err.Error(),
		})
		return
	}

	// Parse timestamp
	var timestamp time.Time
	if req.Timestamp != "" {
		parsedTime, err := time.Parse(time.RFC3339, req.Timestamp)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"status":  http.StatusBadRequest,
				"message": "Invalid timestamp format. Use RFC3339 format (2024-01-15T10:30:00Z)",
			})
			return
		}
		timestamp = parsedTime
	} else {
		timestamp = time.Now()
	}

	// Validate sensor readings (basic validation)
	if req.Temperature < -50 || req.Temperature > 100 {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  http.StatusBadRequest,
			"message": "Temperature must be between -50 and 100 degrees Celsius",
		})
		return
	}

	if req.Humidity < 0 || req.Humidity > 100 {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  http.StatusBadRequest,
			"message": "Humidity must be between 0 and 100 percent",
		})
		return
	}

	// Create sensor data record
	sensorData := database.SensorData{
		DeviceID:    req.DeviceID,
		Temperature: req.Temperature,
		Humidity:    req.Humidity,
		Timestamp:   timestamp,
	}

	if err := s.db.Create(&sensorData).Error; err != nil {
		log.Error("Failed to save sensor data: " + err.Error())
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  http.StatusInternalServerError,
			"message": "Failed to save sensor data",
		})
		return
	}

	// Cache latest reading in Redis for quick access
	cacheKey := "sensor:latest:" + req.DeviceID
	sensorDataJSON := gin.H{
		"device_id":   sensorData.DeviceID,
		"temperature": sensorData.Temperature,
		"humidity":    sensorData.Humidity,
		"timestamp":   sensorData.Timestamp,
	}

	// Set cache with 1 hour expiration
	s.redis.Set(c.Request.Context(), cacheKey, sensorDataJSON, time.Hour)

	c.JSON(http.StatusCreated, gin.H{
		"status":  http.StatusCreated,
		"message": "Sensor data saved successfully",
		"data_id": sensorData.ID,
	})
}

// GetLatestSensorData retrieves the latest sensor reading for a device
func (s *Sensor) GetLatestSensorData(c *gin.Context) {
	deviceID := c.Param("device_id")
	if deviceID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  http.StatusBadRequest,
			"message": "Device ID is required",
		})
		return
	}

	// Try to get from cache first
	cacheKey := "sensor:latest:" + deviceID
	cachedData, err := s.redis.Get(c.Request.Context(), cacheKey).Result()
	if err == nil {
		c.JSON(http.StatusOK, gin.H{
			"status": http.StatusOK,
			"data":   cachedData,
		})
		return
	}

	// If not in cache, get from database
	var sensorData database.SensorData
	if err := s.db.Where("device_id = ?", deviceID).Order("timestamp DESC").First(&sensorData).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{
				"status":  http.StatusNotFound,
				"message": "No sensor data found for device",
			})
		} else {
			log.Error("Failed to get sensor data: " + err.Error())
			c.JSON(http.StatusInternalServerError, gin.H{
				"status":  http.StatusInternalServerError,
				"message": "Failed to retrieve sensor data",
			})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": http.StatusOK,
		"data":   sensorData,
	})
}

// GetAllSensorData retrieves all sensor data with pagination
func (s *Sensor) GetAllSensorData(c *gin.Context) {
	// Parse query parameters
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
	deviceID := c.Query("device_id")
	startDate := c.Query("start_date")
	endDate := c.Query("end_date")

	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 50
	}

	offset := (page - 1) * limit

	// Build query
	query := s.db.Model(&database.SensorData{})

	// Filter by device_id if provided
	if deviceID != "" {
		query = query.Where("device_id = ?", deviceID)
	}

	// Add date filters if provided
	if startDate != "" {
		if startTime, err := time.Parse("2006-01-02", startDate); err == nil {
			query = query.Where("timestamp >= ?", startTime)
		}
	}
	if endDate != "" {
		if endTime, err := time.Parse("2006-01-02", endDate); err == nil {
			query = query.Where("timestamp <= ?", endTime.Add(24*time.Hour))
		}
	}

	// Get total count
	var total int64
	query.Count(&total)

	// Get data with pagination
	var sensorData []database.SensorData
	if err := query.Order("timestamp DESC").Offset(offset).Limit(limit).Find(&sensorData).Error; err != nil {
		log.Error("Failed to get sensor data: " + err.Error())
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  http.StatusInternalServerError,
			"message": "Failed to retrieve sensor data",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": http.StatusOK,
		"data":   sensorData,
		"pagination": gin.H{
			"page":       page,
			"limit":      limit,
			"total":      total,
			"total_page": (total + int64(limit) - 1) / int64(limit),
		},
	})
}
