package mitra

import (
	"net/http"
	"strconv"

	log "xpdisi.id/api/log"

	"github.com/gin-gonic/gin"
	"xpdisi.id/api/database"
)

type mitraScheduleForm struct {
	ID        *int   `json:"id"`
	Day       int    `json:"day"`
	TimeOpen  string `json:"timeOpen" binding:"required"`
	TimeClose string `json:"timeClose" binding:"required"`
	IsOpen    bool   `json:"isOpen" `
	Mitra     int    `json:"mitra"`
}

// AddMitraSchedule add and update mitra shedule
func (m *Mitra) AddMitraSchedule(c *gin.Context) {
	// Bind form
	var form mitraScheduleForm
	if err := c.ShouldBind(&form); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	// Process request
	var err error
	var ops string
	if form.ID != nil {
		// Edit mode
		ops = "Update an mitra schedule data: " + strconv.Itoa(*form.ID)

		var MitraSchedule database.MitraSchedule
		database.DBConn.Where("id = ?", form.ID).Find(&MitraSchedule)

		updateData := make(map[string]interface{})
		if form.TimeOpen != "" {
			updateData["TimeOpen"] = form.TimeOpen
		}
		if form.TimeClose != "" {
			updateData["TimeClose"] = form.TimeClose
		}
		if form.Day != 0 {
			updateData["Day"] = form.Day
		}
		if form.IsOpen == false {
			updateData["IsOpen"] = false
		}
		if form.IsOpen == true {
			updateData["IsOpen"] = true
		}

		err = database.DBConn.Model(&MitraSchedule).Updates(&updateData).Error

	} else {
		// Insert mode
		ops = "Add a new mitra schedule"
		newMitraSchedule := database.MitraSchedule{
			TimeOpen:  form.TimeOpen,
			TimeClose: form.TimeClose,
			IsOpen:    form.IsOpen == true && true,
			Day:       form.Day,
			MitraID:   int(form.Mitra),
		}
		err = database.DBConn.Create(&newMitraSchedule).Error
	}

	if err != nil {
		log.Error(err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	log.Info(ops)

	c.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "message": "Success add an mitra schedule"})
}

func (m *Mitra) ListMitraSchedule(c *gin.Context) {
	var schedule []database.MitraSchedule
	err := database.DBConn.
		Where("mitra_id = ?", c.Params.ByName("mitraId")).
		Preload("Mitra").
		Find(&schedule).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "data": schedule})
}

func DeleteSchedule(c *gin.Context) {
	id := c.Param("id")

	database.DBConn.Exec("DELETE FROM mitra_schedules WHERE id = ?", id)

	err := database.DBConn.Unscoped().Delete(database.MitraSchedule{}, "id = ?", id).Error
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Schedule deleted successfully",
	})
}
