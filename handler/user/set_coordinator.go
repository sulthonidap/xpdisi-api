package user

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"xpdisi.id/api/database"
)

type setCoordinatorBody struct {
	ID int `json:"id" binding:"required"`
}

func (u *User) SetCoordinator(c *gin.Context) {
	var form setCoordinatorBody
	if err := c.ShouldBind(&form); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get selected User
	var user database.User
	u.db.Where("id = ?", form.ID).Find(&user)

	// Get all user kurir with same mitra_id
	var userKurir []database.User
	var err error
	u.db.Where("mitra_id = ? AND role = 'kurir'", user.MitraID).Find(&userKurir)
	err = u.db.Model(&userKurir).Update("Coordinator", false).Error
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Set selected user to coordinator
	err = u.db.Model(&user).Update("Coordinator", true).Error
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, gin.H{
		"message": "Updated successfully",
	})
}
