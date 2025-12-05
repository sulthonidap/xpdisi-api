package user

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"xpdisi.id/api/database"
)

type setPkwtBody struct {
	IDs []int `json:"ids" binding:"required"`
}

func (u *User) SetPkwt(c *gin.Context) {
	var form setPkwtBody
	if err := c.ShouldBind(&form); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var user database.User
	u.db.Where("id IN ?", form.IDs).Find(&user)
	err := u.db.Model(&user).Update("Pkwt", !user.Pkwt).Error
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, gin.H{
		"message": "Updated successfully",
	})
}
