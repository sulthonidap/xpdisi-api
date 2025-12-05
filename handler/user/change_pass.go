package user

import (
	"net/http"
	"time"

	log "xpdisi.id/api/log"

	jwt "github.com/appleboy/gin-jwt/v2"
	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"xpdisi.id/api/database"
)

type changePasswordForm struct {
	OldPassword string `json:"oldPassword" form:"oldPassword"`
	NewPassword string `json:"newPassword" form:"newPassword"`
}

func (u *User) ChangeUserPassword(c *gin.Context) {
	// Prepare form
	var form changePasswordForm
	if err := c.ShouldBind(&form); err != nil {
		log.Error(err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get the user
	claims := jwt.ExtractClaims(c)
	userId := claims["id"]

	// Get the password
	var user database.User
	u.db.
		Select("password, id").
		Where("id = ?", userId).
		First(&user)

	if user.ID == 0 {
		log.Error("User not found")
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	// Check the password
	err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(form.OldPassword))
	if err != nil {
		log.Error("Wrong password " + err.Error())
		c.JSON(http.StatusBadRequest, gin.H{"error": "Wrong password"})
		return
	}

	current := time.Now()
	// Update the password
	pass, _ := bcrypt.GenerateFromPassword([]byte(form.NewPassword), 14)

	object := make(map[string]interface{})
	object["Password"] = string(pass)
	object["LastCpw"] = &current
	object["ForceCpw"] = false
	u.db.Model(&user).Updates(&object)

	c.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "message": "Success change password"})
}
