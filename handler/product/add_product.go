package product

import (
	"net/http"

	log "xpdisi.id/api/log"

	jwt "github.com/appleboy/gin-jwt/v2"
	"github.com/gin-gonic/gin"
	"xpdisi.id/api/database"
)

// Product form
type productForm struct {
	ID   string `form:"id" json:"id"`
	Name string `form:"name" json:"name"`
}

// AddProduct add a user
func (u *Product) AddProduct(c *gin.Context) {
	var form productForm
	if err := c.ShouldBind(&form); err != nil {
		log.Error(err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Only admin are allowed
	claims := jwt.ExtractClaims(c)
	if claims["role"] == "admin" {

		// Check operation
		var err error
		var ops string
		if form.ID != "" && form.ID != "0" {
			// Edit mode
			ops = "Update a product data: " + form.ID
			var product database.Product
			u.db.Where("id = ?", form.ID).Find(&product)

			data := make(map[string]interface{})
			if form.Name != "" {
				data["Name"] = form.Name
			}

			err = u.db.Model(&product).Updates(&data).Error
		} else {
			// Insert mode
			ops = "Add a new product"

			err = u.db.Create(&database.Product{
				Name: form.Name}).Error
		}

		if err != nil {
			log.Error(err)
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		// Activity log
		database.AddActivity(
			claims["username"].(string),
			ops,
			c,
		)

		c.JSON(http.StatusOK, gin.H{
			"status":  http.StatusOK,
			"message": ops})

	} else {
		log.Error("Not allowed")
		c.JSON(http.StatusOK, gin.H{"status": http.StatusForbidden,
			"message": "Not allowed"})
	}
}
