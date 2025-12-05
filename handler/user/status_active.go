package user

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"xpdisi.id/api/database"
)

type statusActiveBody struct {
	IDs []int `json:"ids" binding:"required"`
}

func (u *User) StatusActive(c *gin.Context) {
	var form statusActiveBody
	if err := c.ShouldBind(&form); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Update user's active status
	var user database.User
	u.db.Where("id IN ?", form.IDs).Find(&user)
	err := u.db.Model(&user).Update("Active", !user.Active).Error
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, gin.H{
		"message": "Updated successfully",
	})
}
