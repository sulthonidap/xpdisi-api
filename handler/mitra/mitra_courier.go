package mitra

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"xpdisi.id/api/database"
)

func (m *Mitra) ListCourierByMitra(c *gin.Context) {
	mitraID := c.Params.ByName("mitraId")
	var couriers []database.User

	if err := m.db.Joins("LEFT JOIN courier_mitras ON courier_mitras.user_id = users.id").
		Where("courier_mitras.mitra_id = ?", mitraID).
		Find(&couriers).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": http.StatusInternalServerError, "error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "data": couriers})
}
