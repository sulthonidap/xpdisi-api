package mitra

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"xpdisi.id/api/database"
)

type mitraFareActiveBody struct {
	ID int `json:"id" form:"id" binding:"required"`
}

type mitraFareAlwaysTrueBody struct {
	ID int `json:"id" form:"id" binding:"required"`
}

func MitraFareActive(c *gin.Context) {
	var form mitraFareActiveBody
	if err := c.ShouldBind(&form); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var mitra database.Mitra
	database.DBConn.Where("id = ?", form.ID).Find(&mitra)
	err := database.DBConn.Model(&mitra).Update("is_Fare", !mitra.IsFare).Error
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, gin.H{
		"message": "Set Fare successfully",
	})
}

func MitraFareAlwaysTrue(c *gin.Context) {
	var form mitraFareAlwaysTrueBody
	if err := c.ShouldBind(&form); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var mitra database.Mitra
	database.DBConn.Where("id = ?", form.ID).Find(&mitra)
	err := database.DBConn.Model(&mitra).Update("is_Fare", true).Error
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, gin.H{
		"message": "isFare set to True",
	})
}

func MitraFareDeactive(c *gin.Context) {
	var form mitraFareActiveBody
	if err := c.ShouldBind(&form); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var mitra database.Mitra
	database.DBConn.Where("id = ?", form.ID).Find(&mitra)
	err := database.DBConn.Model(&mitra).Update("is_Fare", false).Error
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, gin.H{
		"message": "isFare set to False",
	})
}
