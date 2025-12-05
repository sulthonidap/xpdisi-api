package customer

import (
	"fmt"
	"net/http"

	log "xpdisi.id/api/log"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"xpdisi.id/api/database"
)

// registerForm register form
type registerForm struct {
	Phone    string `form:"phone" binding:"required"`
	Password string `form:"password" binding:"required"`
}

// RegisterCustomer register customer
func (u *Customer) RegisterCustomer(c *gin.Context) {
	// Bind form
	var form registerForm
	if err := c.ShouldBind(&form); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Check phone exist
	phoneExist := checkPhoneExist(form.Phone)
	if phoneExist {
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Errorf("phone already exist")})
		return
	}

	// Save customer
	pass, _ := bcrypt.GenerateFromPassword([]byte(form.Password), 14)
	customer := database.Customer{
		Phone:    form.Phone,
		Password: string(pass),
	}

	err := database.DBConn.Create(&customer).Error

	if err != nil {
		log.Error(err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Finish
	c.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "message": "Success registering customer."})
}

type checkForm struct {
	Phone string `form:"phone"`
}

func CheckPhone(c *gin.Context) {
	// Bind form
	var form checkForm
	if err := c.ShouldBind(&form); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Check phone exist
	phoneExist := checkPhoneExist(form.Phone)
	if phoneExist {
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Errorf("phone already exist")})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "message": "Phone not exist"})
}

// checkPhoneExist check given phone already exist
func checkPhoneExist(phone string) bool {
	var customer database.Customer
	database.DBConn.Where("phone = ?", phone).Find(&customer)
	return customer.ID != 0
}
