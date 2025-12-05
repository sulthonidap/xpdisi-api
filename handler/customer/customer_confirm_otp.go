package customer

import (
	"net/http"
	"time"

	log "xpdisi.id/api/log"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"xpdisi.id/api/database"
)

type forgotConfirmForm struct {
	Token    string `form:"token"`
	Pin      string `form:"pin"`
	Password string `form:"password" binding:"required"`
}

// ForgotPassword customer
func ConfirmOTP(c *gin.Context) {
	// Extract form
	var form forgotConfirmForm
	if err := c.ShouldBind(&form); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	var customer database.Customer
	if form.Pin != "" {
		database.DBConn.
			Where("pin = ?", form.Pin).
			Find(&customer)

		if customer.ID == 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Not found"})
			return
		}
	}

	today := time.Now()
	expired := today.Sub(*customer.ResetDate).Minutes()
	if expired > 10 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Pin expired"})
		return
	}

	// If valid, reset password
	// Encrypt pass
	pass, _ := bcrypt.GenerateFromPassword([]byte(form.Password), 14)
	err := database.DBConn.Model(&customer).Updates(map[string]interface{}{
		"password": string(pass),
	}).Error

	if err != nil {
		log.Error(err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "message": "Success"})
}
