package product

import (
	"net/http"

	log "xpdisi.id/api/log"

	"github.com/gin-gonic/gin"
	"xpdisi.id/api/database"
)

func (u *Product) ViewProduct(c *gin.Context) {
	productID := c.Param("productId")

	// Get single data product
	var data database.Product
	err := u.db.Where("id = ?", productID).Find(&data).Error
	if err != nil {
		log.Error(err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "data": data})
}
