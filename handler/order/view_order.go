package order

import (
	"net/http"

	log "xpdisi.id/api/log"

	jwt "github.com/appleboy/gin-jwt/v2"
	"github.com/gin-gonic/gin"
	"xpdisi.id/api/database"
)

// View order show single Document
func (u *Order) ViewOrder(c *gin.Context) {
	claims := jwt.ExtractClaims(c)
	role := claims["role"].(string)

	mitraIDFloat, _ := claims["mitraID"].(float64)
	mitraID := int(mitraIDFloat)

	orderID := c.Param("orderId")

	// Get data order
	var data database.Order
	sql := u.db.Table("orders")
	err := sql.Where("id = ?", orderID).
		Preload("Mitra").
		Preload("User").
		Preload("AssignedBy").
		Preload("Regency").
		Preload("District").
		Preload("Village").
		Preload("Customer").
		First(&data).Error

	if err != nil {
		log.Error(err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	intMitraID := *data.MitraID

	// Validasi khusus untuk kurir
	if role == "kurir" {
		userID := int(claims["id"].(float64))

		// Kurir hanya bisa melihat order yang di-assign kepada mereka
		if data.UserID == nil || *data.UserID != userID {
			c.JSON(http.StatusForbidden, gin.H{"status": http.StatusForbidden, "message": "You can only view orders assigned to you"})
			return
		}
	} else {
		// Validasi untuk role lain (admin, mitra, cco, dll)
		if mitraID > 0 && intMitraID != mitraID {
			c.JSON(http.StatusForbidden, gin.H{"status": http.StatusForbidden, "message": "Forbidden"})
			return
		}
	}

	c.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "data": data})
}

// View order show single Document on customer
func DetailOrder(c *gin.Context) {
	orderID := c.Param("orderId")

	// Get data order
	var data database.Order
	sql := database.DBConn.Table("orders")
	err := sql.Where("id = ?", orderID).
		Preload("Mitra").
		Preload("User").
		Preload("AssignedBy").
		Preload("Regency").
		Preload("District").
		Preload("Village").
		Preload("Customer").
		First(&data).Error

	if err != nil {
		log.Error(err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "data": data})
}
