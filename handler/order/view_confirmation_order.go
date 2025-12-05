package order

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"xpdisi.id/api/database"
)

// ViewDocument show single Document
func (u *Order) ViewConfirmation(c *gin.Context) {
	token := c.Param("token")

	// Get data order
	var data database.Order
	u.db.Where("payment_token = ?", token).
		Preload("Mitra").
		Preload("MitraProduct").
		Preload("MitraProduct.Product").
		Find(&data)
	c.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "data": data})
}
