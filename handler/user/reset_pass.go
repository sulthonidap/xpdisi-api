package user

import (
	"net/http"

	log "xpdisi.id/api/log"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"xpdisi.id/api/database"
)

type resetPasswordForm struct {
	User     string `form:"user" binding:"required"`
	Password string `form:"password" binding:"required"`
}

func (u *User) ResetUserPassword(c *gin.Context) {
	// Prepare form
	var form resetPasswordForm
	if err := c.ShouldBind(&form); err != nil {
		log.Error(err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get the password
	var user database.User
	u.db.
		Select("password, id").
		Where("id = ?", form.User).
		First(&user)

	if user.ID == 0 {
		log.Error("User not found")
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	// Update the password
	pass, _ := bcrypt.GenerateFromPassword([]byte(form.Password), 14)
	u.db.Model(&user).Update("password", pass)

	c.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "message": "Success reset password"})
}
