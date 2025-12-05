package presence

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	log "xpdisi.id/api/log"

	jwt "github.com/appleboy/gin-jwt/v2"
	"github.com/gin-gonic/gin"
	"github.com/golang-module/carbon/v2"
	"xpdisi.id/api/database"
	"xpdisi.id/api/helper"
)

type presenceForm struct {
	ID                 *int       `form:"id" json:"id"`
	TimeStart          *time.Time `gorm:"type:datetime" form:"timestart" json:"timestart"`
	TimeStartPhoto     string     `form:"timestartphoto" json:"timestartphoto"`
	TimeStartLatitude  string     `form:"timestartlatitude" json:"timestartlatitude"`
	TimeStartLongitude string     `form:"timestartlongitude" json:"timestartlongitude"`
	TimeStartLocation  string     `form:"timestartlocation" json:"timestartlocation"`
	TimeEndPhoto       string     `form:"timeendphoto" json:"timeendphoto"`
	TimeEndLatitude    string     `form:"timeendlatitude" json:"timeendlatitude"`
	TimeEndLongitude   string     `form:"timeendlongitude" json:"timeendlongitude"`
	TimeEndLocation    string     `form:"timeendlocation" json:"timeendlocation"`
	TimeEnd            *time.Time `gorm:"type:datetime" form:"timeend" json:"timeend"`
	User               int        `form:"user" json:"user"`
	Mitra              int        `form:"mitra" json:"mitraid"`
}

func CCOPresence(c *gin.Context) {
	var form presenceForm
	if err := c.ShouldBind(&form); err != nil {
		log.Error(err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	claims := jwt.ExtractClaims(c)
	if claims["role"] != "cco" {
		log.Error("Bad request")
		c.JSON(http.StatusBadRequest, gin.H{"status": http.StatusBadRequest, "message": "Bad request"})
		return
	}

	var ops string
	if form.ID != nil {
		// Edit mode
		ops = "Update presence: " + strconv.Itoa(*form.ID)

		if form.TimeStart == nil {
			log.Error("TimeStart ululul is nil")
			c.JSON(http.StatusBadRequest, gin.H{"error": "TimeStart ululul is required"})
			return
		}

		var presence database.Presence
		if err := database.DBConn.Where("id = ?", form.ID).First(&presence).Error; err != nil {
			log.Error(err)
			c.JSON(http.StatusNotFound, gin.H{"error": "Presence tidak ditemukan"})
			return
		}

		// Variabel untuk menyimpan distance check-out
		var checkoutDistance float64 = 0

		// Validasi lokasi untuk check-out (jika ada koordinat TimeEnd)
		if form.TimeEndLatitude != "" && form.TimeEndLongitude != "" {
			// Ambil data mitra untuk validasi lokasi
			var mitra database.Mitra
			if err := database.DBConn.Where("id = ?", presence.MitraID).First(&mitra).Error; err != nil {
				log.Error(err)
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data mitra"})
				return
			}

			// Validasi jarak check-out
			distance, isValid, err := helper.ValidateLocationDistance(
				form.TimeEndLatitude,
				form.TimeEndLongitude,
				mitra.Latitude,
				mitra.Longitude,
				mitra.PresenceDistanceMax,
			)
			if err != nil {
				log.Error(err)
				c.JSON(http.StatusBadRequest, gin.H{"error": "Koordinat tidak valid"})
				return
			}
			if !isValid {
				log.Error(fmt.Sprintf("Jarak check-out terlalu jauh: %.2f km (maksimal: %.2f km)", distance, mitra.PresenceDistanceMax))
				c.JSON(http.StatusBadRequest, gin.H{
					"error": fmt.Sprintf("Lokasi check-out terlalu jauh dari mitra"),
					"distance": distance,
					"max_distance": mitra.PresenceDistanceMax,
				})
				return
			}
			checkoutDistance = distance
		}

		updateData := map[string]interface{}{}
		if form.TimeEnd != nil { // Check if TimeEnd is not nil
			updateData["TimeEnd"] = *form.TimeEnd
		}
		if form.TimeEndPhoto != "" {
			updateData["TimeEndPhoto"] = form.TimeEndPhoto
		}
		if form.TimeEndLatitude != "" {
			updateData["TimeEndLatitude"] = form.TimeEndLatitude
		}
		if form.TimeEndLongitude != "" {
			updateData["TimeEndLongitude"] = form.TimeEndLongitude
		}
		if form.TimeEndLocation != "" {
			updateData["TimeEndLocation"] = form.TimeEndLocation
		}

		if err := database.DBConn.Model(&presence).Updates(updateData).Error; err != nil {
			log.Error(err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		// Activity log
		database.AddActivity(claims["username"].(string), ops, c)
		
		// Response dengan distance check-out
		response := gin.H{
			"status":  http.StatusOK,
			"message": ops,
		}
		if checkoutDistance > 0 {
			response["distance_checkout"] = checkoutDistance
		}
		c.JSON(http.StatusOK, response)
		return
	} else {
		// Insert mode
		ops = "Create presence"
		if form.TimeStart == nil {
			log.Error("TimeStart is nil")
			c.JSON(http.StatusBadRequest, gin.H{"error": "TimeStart is required"})
			return
		}

		// Validasi koordinat check-in wajib
		if form.TimeStartLatitude == "" || form.TimeStartLongitude == "" {
			log.Error("Koordinat check-in tidak boleh kosong")
			c.JSON(http.StatusBadRequest, gin.H{"error": "Koordinat check-in (timestartlatitude dan timestartlongitude) wajib diisi"})
			return
		}

		// Ambil data mitra untuk validasi lokasi
		var mitra database.Mitra
		if err := database.DBConn.Where("id = ?", form.Mitra).First(&mitra).Error; err != nil {
			log.Error(err)
			c.JSON(http.StatusNotFound, gin.H{"error": "Data mitra tidak ditemukan"})
			return
		}

		// Validasi jarak check-in
		distance, isValid, err := helper.ValidateLocationDistance(
			form.TimeStartLatitude,
			form.TimeStartLongitude,
			mitra.Latitude,
			mitra.Longitude,
			mitra.PresenceDistanceMax,
		)
		if err != nil {
			log.Error(err)
			c.JSON(http.StatusBadRequest, gin.H{"error": "Koordinat tidak valid"})
			return
		}
		if !isValid {
			log.Error(fmt.Sprintf("Jarak check-in terlalu jauh: %.2f km (maksimal: %.2f km)", distance, mitra.PresenceDistanceMax))
			c.JSON(http.StatusBadRequest, gin.H{
				"error": fmt.Sprintf("Lokasi check-in terlalu jauh dari mitra."),
				"distance": distance,
				"max_distance": mitra.PresenceDistanceMax,
			})
			return
		}

		parsedTimeStart := *form.TimeStart
		var parsedTimeEnd *time.Time
		if form.TimeEnd != nil {
			parsedTimeEnd = form.TimeEnd
		}

		newPresence := database.Presence{
			TimeStart:          &parsedTimeStart,
			TimeStartPhoto:     form.TimeStartPhoto,
			TimeStartLatitude:  form.TimeStartLatitude,
			TimeStartLongitude: form.TimeStartLongitude,
			TimeStartLocation:  form.TimeStartLocation,
			TimeEnd:            parsedTimeEnd,
			TimeEndPhoto:       form.TimeEndPhoto,
			TimeEndLatitude:    form.TimeEndLatitude,
			TimeEndLongitude:   form.TimeEndLongitude,
			TimeEndLocation:    form.TimeEndLocation,
			IsPresence:         true,
			UserID:             int(form.User),
			MitraID:            int(form.Mitra),
		}
		if err := database.DBConn.Create(&newPresence).Error; err != nil {
			log.Error(err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		// Activity log
		database.AddActivity(claims["username"].(string), ops, c)
		
		// Response dengan distance check-in
		c.JSON(http.StatusOK, gin.H{
			"status":           http.StatusOK,
			"message":          ops,
			"distance_checkin": distance,
			"max_distance":     mitra.PresenceDistanceMax,
		})
		return
	}

	// Activity log
	database.AddActivity(claims["username"].(string), ops, c)
	c.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "message": ops})
}

func CheckCCOPresence(c *gin.Context) {
	tz := c.Query("tz")
	if tz == "" {
		tz = "Asia/Jakarta"
	}

	// Day Start and Day End
	today := carbon.SetTimezone(tz).Now()
	startOfCurrentDay := today.StartOfDay().Carbon2Time()
	endOfCurrentDay := today.EndOfDay().Carbon2Time()

	// Check cco presence
	claims := jwt.ExtractClaims(c)
	var data database.Presence
	database.DBConn.
		Preload("User").
		Where("user_id = ?", claims["id"]).
		Where("time_start BETWEEN ? AND ?", startOfCurrentDay, endOfCurrentDay).
		Find(&data)
	c.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "data": data})

}

func CourierPresence(c *gin.Context) {
	var form presenceForm
	if err := c.ShouldBind(&form); err != nil {
		log.Error(err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	claims := jwt.ExtractClaims(c)
	if claims["role"] != "kurir" {
		log.Error("Bad request")
		c.JSON(http.StatusBadRequest, gin.H{"status": http.StatusBadRequest, "message": "Bad request"})
		return
	}

	var ops string
	if form.ID != nil {
		// Edit mode
		ops = "Update presence: " + strconv.Itoa(*form.ID)

		if form.TimeStart == nil {
			log.Error("TimeStart ululul is nil")
			c.JSON(http.StatusBadRequest, gin.H{"error": "TimeStart ululul is required"})
			return
		}
		parsedTimeEnd := *form.TimeEnd // Dereference the pointer to get the time.Time value

		var presence database.CourierPresence
		database.DBConn.Where("id = ?", form.ID).Find(&presence)

		updateData := map[string]interface{}{}
		if form.TimeEnd != nil { // Check if TimeEnd is not nil
			updateData["TimeEnd"] = parsedTimeEnd // Use parsedTimeEnd here
		}
		if form.TimeEndPhoto != "" {
			updateData["TimeEndPhoto"] = form.TimeEndPhoto
		}
		if form.TimeEndLatitude != "" {
			updateData["TimeEndLatitude"] = form.TimeEndLatitude
		}
		if form.TimeEndLongitude != "" {
			updateData["TimeEndLongitude"] = form.TimeEndLongitude
		}
		if form.TimeEndLocation != "" {
			updateData["TimeEndLocation"] = form.TimeEndLocation
		}

		if err := database.DBConn.Model(&presence).Updates(updateData).Error; err != nil {
			log.Error(err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
	} else {
		// Insert mode
		ops = "Create presence"
		if form.TimeStart == nil {
			log.Error("TimeStart is nil")
			c.JSON(http.StatusBadRequest, gin.H{"error": "TimeStart is required"})
			return
		}
		// if form.TimeEnd == nil {
		// 	log.Error("TimeEnd is nil")
		// 	c.JSON(http.StatusBadRequest, gin.H{"error": "TimeEnd is required"})
		// 	return
		// }

		parsedTimeStart := *form.TimeStart // Dereference the pointer to get the time.Time value
		parsedTimeEnd := *form.TimeEnd     // Dereference the pointer to get the time.Time value

		newPresence := database.CourierPresence{
			TimeStart:          &parsedTimeStart,
			TimeStartPhoto:     form.TimeStartPhoto,
			TimeStartLatitude:  form.TimeStartLatitude,
			TimeStartLongitude: form.TimeStartLongitude,
			TimeStartLocation:  form.TimeStartLocation,
			TimeEnd:            &parsedTimeEnd,
			TimeEndPhoto:       form.TimeEndPhoto,
			TimeEndLatitude:    form.TimeEndLatitude,
			TimeEndLongitude:   form.TimeEndLongitude,
			TimeEndLocation:    form.TimeEndLocation,
			IsPresence:         true,
			UserID:             int(form.User),  // Adding missing fields
			MitraID:            int(form.Mitra), // Adding missing fields
		}
		if err := database.DBConn.Create(&newPresence).Error; err != nil {
			log.Error(err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
	}

	// Activity log
	database.AddActivity(claims["username"].(string), ops, c)
	c.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "message": ops})
}


func CheckCourierPresence(c *gin.Context) {
	tz := c.Query("tz")
	if tz == "" {
		tz = "Asia/Jakarta"
	}

	// Day Start and Day End
	today := carbon.SetTimezone(tz).Now()
	startOfCurrentDay := today.StartOfDay().Carbon2Time()
	endOfCurrentDay := today.EndOfDay().Carbon2Time()

	// Check courier presence
	claims := jwt.ExtractClaims(c)
	var data database.CourierPresence
	database.DBConn.
		Preload("User").
		Where("user_id = ?", claims["id"]).
		Where("time_start BETWEEN ? AND ?", startOfCurrentDay, endOfCurrentDay).
		Find(&data)
	c.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "data": data})

}

func DeletePresence(c *gin.Context) {
	id := c.Param("id")

	database.DBConn.Exec("DELETE FROM presences WHERE id = ?", id)

	err := database.DBConn.Unscoped().Delete(database.Presence{}, "id = ?", id).Error
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "absen deleted successfully",
	})
}

func DeletePresenceKurir(c *gin.Context) {
	id := c.Param("id")

	database.DBConn.Exec("DELETE FROM courier_presences WHERE id = ?", id)

	err := database.DBConn.Unscoped().Delete(database.CourierPresence{}, "id = ?", id).Error
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "absen deleted successfully",
	})
}
