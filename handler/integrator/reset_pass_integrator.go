package integrator

import (
	"net/http"

	log "xpdisi.id/api/log"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"xpdisi.id/api/database"
)

type resetPasswordForm struct {
	Integrator string `form:"integrator" binding:"required"`
	Password   string `form:"password" binding:"required"`
}

func (u *Integrator) ResetPassword(c *gin.Context) {
	// Prepare form
	var form resetPasswordForm
	if err := c.ShouldBind(&form); err != nil {
		log.Error(err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get the password
	var integrator database.Integrator
	err := u.db.
		Select("password, id").
		Where("id = ?", form.Integrator).
		First(&integrator).Error
	if err != nil {
		log.Error(err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if integrator.ID == 0 {
		log.Error("User not found")
		c.JSON(http.StatusBadRequest, gin.H{"error": "User not found"})
		return
	}

	// Update the password
	pass, err := bcrypt.GenerateFromPassword([]byte(form.Password), 14)
	if err != nil {
		log.Error(err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err = u.db.Model(&integrator).Update("password", pass).Error
	if err != nil {
		log.Error(err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "message": "Success reset password"})
}
