package order

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"xpdisi.id/api/database"
)

// ViewDocument show single Document
func (u *Order) OrderInvoice(c *gin.Context) {
	token := c.Param("token")
	var data database.Order

	// Get data order
	u.db.Where("payment_token = ?", token).
		Preload("Mitra").
		Preload("MitraProduct").
		Preload("MitraProduct.Product").
		Find(&data)
	c.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "data": data})
}

func (u *Order) OrderInvoiceBIC(c *gin.Context) {
	bic := c.Param("bic")
	var data []database.Order

	result := u.db.Where("bic = ?", bic).
		Preload("Mitra").
		Preload("MitraProduct").
		Preload("MitraProduct.Product").
		Order("created_at desc").
		Limit(1).
		Find(&data)

	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status": http.StatusInternalServerError,
			"error":  result.Error.Error(),
		})
		return
	}

	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{
			"status":  http.StatusNotFound,
			"message": "Orders not found",
		})
		return
	}

	var responseData []gin.H
	for _, order := range data {
		responseData = append(responseData, gin.H{
			"CreatedAt":    order.CreatedAt,
			"PaymentToken": order.PaymentToken,
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"status": http.StatusOK,
		"data":   responseData,
	})
}
