package integrator

import (
	"net/http"

	log "xpdisi.id/api/log"

	"github.com/gin-gonic/gin"
)

type listIntegrator struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Username string `json:"username"`
	Webhook  string `json:"webhook"`
}

// ListIntegrator list all integrator data
func (u *Integrator) ListIntegrator(c *gin.Context) {
	var integrators []listIntegrator

	// Get list integrator
	sql := u.db.Table("integrators")

	err := sql.Select("id, name, username, webhook").
		Find(&integrators).Error

	if err != nil {
		log.Error(err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "data": integrators})
}
