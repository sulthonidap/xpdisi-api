package mitra

import (
	"net/http"
	"strconv"

	jwt "github.com/appleboy/gin-jwt/v2"
	"github.com/gin-gonic/gin"
	"xpdisi.id/api/database"
	log "xpdisi.id/api/log"
)

type mitraTargetForm struct {
	ID          *int `json:"id"`
	Month       int  `json:"month" binding:"required"`
	Year        int  `json:"year" binding:"required"`
	TargetOrder int  `json:"targetOrder" binding:"required"`
	Mitra       int  `json:"mitra" binding:"required"`
}

// AddmitraTarget add and update mitra tiering
func (m *Mitra) AddMitraTarget(c *gin.Context) {
	// Bind form
	var form mitraTargetForm
	if err := c.ShouldBind(&form); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Process request
	var err error
	var ops string
	if form.ID != nil {
		// Edit mode
		ops = "Update an mitra target data: " + strconv.Itoa(*form.ID)

		var mitraTarget database.MitraTarget
		database.DBConn.First(&mitraTarget, form.ID)

		mitraTarget.MitraID = form.Mitra
		mitraTarget.Month = form.Month
		mitraTarget.Year = form.Year
		mitraTarget.TargetOrder = form.TargetOrder

		err = database.DBConn.Save(&mitraTarget).Error

	} else {
		// Insert mode
		ops = "Add a new mitra tiering"
		newmitraTarget := database.MitraTarget{
			Month:       form.Month,
			Year:        form.Year,
			TargetOrder: form.TargetOrder,
			MitraID:     form.Mitra,
		}
		err = database.DBConn.Create(&newmitraTarget).Error
	}

	if err != nil {
		log.Error(err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Activity log
	claims := jwt.ExtractClaims(c)
	database.AddActivity(
		claims["phone"].(string),
		ops,
		c)

	c.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "message": "Success add an mitra tiering"})
}

func (m *Mitra) ListMitraTarget(c *gin.Context) {
	var target []database.MitraTarget
	err := database.DBConn.
		Where("mitra_id = ?", c.Params.ByName("mitraId")).
		Find(&target).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "data": target})
}
