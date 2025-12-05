package mitra

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"xpdisi.id/api/database"
)

type mitraActiveBody struct {
	ID int `json:"id" form:"id" binding:"required"`
}

func MitraActive(c *gin.Context) {
	var form mitraActiveBody
	if err := c.ShouldBind(&form); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var mitra database.Mitra
	database.DBConn.Where("id = ?", form.ID).Find(&mitra)
	err := database.DBConn.Model(&mitra).Update("active", !mitra.Active).Error
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, gin.H{
		"message": "Updated successfully",
	})
}
