package mitra

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"xpdisi.id/api/database"
)

type setForceCloseBody struct {
	ID int `json:"id" binding:"required"`
}

func SetForceClose(c *gin.Context) {
	var form setForceCloseBody
	if err := c.ShouldBind(&form); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Update mitra's schedule
	var mitra database.Mitra
	database.DBConn.Where("id = ?", form.ID).Find(&mitra)
	err := database.DBConn.Model(&mitra).Update("IsForceClose", !mitra.IsForceClose).Error
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, gin.H{
		"message": "Updated successfully",
	})
}
