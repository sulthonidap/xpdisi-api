package region

import (
	"net/http"

	log "xpdisi.id/api/log"

	"github.com/gin-gonic/gin"
	"xpdisi.id/api/database"
)

func (u *Region) ViewRegency(c *gin.Context) {
	regencyId := c.Param("regencyId")

	// Get single data regency
	var data database.Regency
	err := u.db.Where("id = ?", regencyId).Find(&data).Error
	if err != nil {
		log.Error(err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "data": data})
}
