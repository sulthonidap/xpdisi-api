package customer

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"xpdisi.id/api/database"
	"xpdisi.id/api/handler/notification"
	"xpdisi.id/api/helper"
)

type forgotRequestForm struct {
	Phone string `form:"phone"`
}

// RequestForgotPassword send token to customer to reset the password
func RequestOTP(c *gin.Context) {
	// Extract form
	var form forgotRequestForm
	if err := c.ShouldBind(&form); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if form.Phone != "" {
		var customer database.Customer
		if err := database.DBConn.Where("phone = ?", form.Phone).Find(&customer).Error; err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to retrieve customer"})
			return
		}
		if customer.Phone != "" {
			// cause we send to phone, we use pin not token
			// generate pin
			pin := helper.GenerateRandomNumber(6)
			if err := database.DBConn.Model(&customer).Updates(
				map[string]interface{}{
					"pin":        pin,
					"reset_date": time.Now(),
				}).Error; err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to update customer"})
				return
			}

			// Send phone pin
			msg := `xpdisi - ` + customer.Pin + ` adalah kode reset password anda. PENTING: demi keamanan akun, mohon tidak menyebarkan kode ke orang lain atau pihak xpdisi. \n - *Do not reply*`
			if err := notification.SendWhatsappNotification(msg, customer.Phone, ""); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to send phone pin"})
				return
			}
		}

	}

	c.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "message": "Success"})

}
