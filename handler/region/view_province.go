package region

import (
	"net/http"

	log "xpdisi.id/api/log"

	"github.com/gin-gonic/gin"
	"xpdisi.id/api/database"
)

func (u *Region) ViewProvince(c *gin.Context) {
	provinceId := c.Param("provinceId")

	// Get single data province
	var data database.Province
	err := u.db.Where("id = ?", provinceId).Find(&data).Error
	if err != nil {
		log.Error(err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "data": data})
}
