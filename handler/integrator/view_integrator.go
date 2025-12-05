package integrator

import (
	"net/http"

	log "xpdisi.id/api/log"

	"github.com/gin-gonic/gin"
	"xpdisi.id/api/database"
)

func (u *Integrator) ViewIntegrator(c *gin.Context) {
	integratorID := c.Param("integratorId")

	// Get single data integrator
	var data database.Integrator
	err := u.db.Where("id = ?", integratorID).Find(&data).Error
	if err != nil {
		log.Error(err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "data": data})
}
