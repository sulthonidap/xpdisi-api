package mitra

import (
	"net/http"
	"strconv"

	log "xpdisi.id/api/log"

	jwt "github.com/appleboy/gin-jwt/v2"
	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
	"xpdisi.id/api/database"
)

type mitraProductForm struct {
	ID         *int            `json:"id"`
	Price      decimal.Decimal `json:"price" binding:"required"`
	PriceKurir decimal.Decimal `json:"priceKurir" binding:"required"`
	Mitra      int             `json:"mitra" binding:"required"`
	Product    int             `json:"product" binding:"required"`
}

// AddMitraProduct add and update mitra product
func (m *Mitra) AddMitraProduct(c *gin.Context) {
	// Bind form
	var form mitraProductForm
	if err := c.ShouldBind(&form); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Process request
	var err error
	var ops string
	if form.ID != nil {
		// Edit mode
		ops = "Update an mitra product data: " + strconv.Itoa(*form.ID)

		var mitraProduct database.MitraProduct
		database.DBConn.First(&mitraProduct, form.ID)

		mitraProduct.MitraID = form.Mitra
		mitraProduct.ProductID = form.Product
		mitraProduct.Price = form.Price
		mitraProduct.PriceKurir = form.PriceKurir

		err = database.DBConn.Save(&mitraProduct).Error

	} else {
		// Insert mode
		ops = "Add a new mitra product"
		newMitraProduct := database.MitraProduct{
			Price:      form.Price,
			PriceKurir: form.PriceKurir,
			MitraID:    form.Mitra,
			ProductID:  form.Product,
		}
		err = database.DBConn.Create(&newMitraProduct).Error
	}

	if err != nil {
		log.Error(err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Activity log
	claims := jwt.ExtractClaims(c)
	database.AddActivity(
		claims["phone"].(string),
		ops,
		c)

	c.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "message": "Success add an mitra product"})
}

func (m *Mitra) ListProductByMitra(c *gin.Context) {
	var products []database.MitraProduct
	err := database.DBConn.
		Where("mitra_id = ?", c.Params.ByName("mitraId")).
		Preload("Product").
		Find(&products).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "data": products})
}

func (m *Mitra) ListProductBySlugMitra(c *gin.Context) {
	var products []database.MitraProduct

	slug := c.Query("slug")
	err := database.DBConn.
		Where("m.slug = ?", slug).
		Joins("LEFT JOIN mitras m ON m.id = mitra_products.mitra_id").
		Preload("Product").
		Find(&products).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "data": products})
}
