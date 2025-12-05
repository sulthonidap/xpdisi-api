package user

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"xpdisi.id/api/database"
)

type userForceCpwBody struct {
	ID int `json:"id" binding:"required"`
}

func (u *User) UserForceCpw(c *gin.Context) {
	var form userForceCpwBody
	if err := c.ShouldBind(&form); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var user database.User
	database.DBConn.Where("id = ?", form.ID).Find(&user)
	err := database.DBConn.Model(&user).Update("ForceCpw", !user.ForceCpw).Error
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, gin.H{
		"message": "Updated successfully",
	})
}
