package mitra

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"xpdisi.id/api/database"
)

func (m *Mitra) ListCcoByMitra(c *gin.Context) {
	var listkurir []database.User
	err := database.DBConn.
		Where("mitra_id = ?", c.Params.ByName("mitraId")).
		Where("role = 'cco'").
		Find(&listkurir).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "data": listkurir})
}
