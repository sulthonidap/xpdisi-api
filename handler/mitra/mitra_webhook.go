package mitra

import (
	"net/http"
	"strconv"

	jwt "github.com/appleboy/gin-jwt/v2"
	"github.com/gin-gonic/gin"
	"xpdisi.id/api/database"
)

type AddMitraWebhookUrl struct {
	ID         *int   `json:"id"`
	WebhookUrl string `json:"webhookUrl"`
	// include other fields as necessary
}

func AddMitraWebhook(c *gin.Context) {
	var form AddMitraWebhookUrl // Change Mitra to AddMitraWebhookUrl
	if err := c.ShouldBindJSON(&form); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	// Only admin are allowed
	claims := jwt.ExtractClaims(c)
	if claims["role"] == "admin" || claims["role"] == "integrator" {

		// Check operation
		var err error
		var ops string
		if form.ID != nil {
			// Edit mode
			ops = "Successfully updated mitra webhook " + strconv.Itoa(*form.ID)
			var mitra database.Mitra
			database.DBConn.Where("id = ?", form.ID).Find(&mitra)
			mitra.WebhookUrl = form.WebhookUrl
			err = database.DBConn.Save(&mitra).Error
		} else {
			// Insert mode
			ops = "Add a new mitra"

			err = database.DBConn.Create(&form).Error
		}
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": err.Error(),
			})
			return
		}
		c.JSON(http.StatusOK, gin.H{
			"status": http.StatusOK,
			"ops":    ops,
		})
	} else {
		c.JSON(http.StatusUnauthorized, gin.H{
			"status": http.StatusUnauthorized,
			"error":  "Unauthorized",
		})
	}
}
