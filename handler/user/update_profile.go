package user

import (
	"fmt"
	"net/http"

	log "xpdisi.id/api/log"

	jwt "github.com/appleboy/gin-jwt/v2"
	"github.com/gin-gonic/gin"
	"xpdisi.id/api/database"
)

type updateProfileForm struct {
	Fullname string `json:"fullName" form:"fullname"`
	Username string `json:"username" form:"username"`
	Avatar   string `json:"avatar" form:"avatar"`
}

func (u *User) UpdateProfile(c *gin.Context) {
	// Prepare form
	var form updateProfileForm
	if err := c.ShouldBind(&form); err != nil {
		log.Error(err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get the user
	claims := jwt.ExtractClaims(c)
	username := fmt.Sprintf("%v", claims["username"])
	var user database.User
	u.db.
		Where("username = ?", username).
		First(&user)

	if user.ID == 0 {
		log.Error("User not found")
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Errorf("user not found")})
		return
	}

	// Update the profile
	err := u.db.Model(&user).Updates(database.User{
		Fullname: form.Fullname,
		Username: form.Username,
		Avatar:   form.Avatar,
	}).Error

	if err != nil {
		log.Error(err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "data": user})
}
