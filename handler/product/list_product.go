package product

import (
	"net/http"

	log "xpdisi.id/api/log"

	"github.com/gin-gonic/gin"
)

type listProduct struct {
	ID   int64
	Name string `json:"name"`
}

// ListProduct list all product data
func (u *Product) ListProduct(c *gin.Context) {
	var products []listProduct

	// Get list data product
	sql := u.db.Table("products")
	err := sql.Select("id, name").
		Find(&products).Error
	if err != nil {
		log.Error(err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "data": products})
}
