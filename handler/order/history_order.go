package order

import (
	"net/http"
	"strconv"

	jwt "github.com/appleboy/gin-jwt/v2"
	"github.com/gin-gonic/gin"
	"xpdisi.id/api/database"
)

func HistoryOrder(c *gin.Context) {
	var orders []database.Order
	claims := jwt.ExtractClaims(c)

	// Get data order
	database.DBConn.
		Where("customer_id = ?", claims["id"]).
		Where("finish_date IS NOT NULL").
		Preload("Mitra").
		Preload("Customer").
		Find(&orders)
	c.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "data": orders})
}

func RecentOrder(c *gin.Context) {
	var orders []database.Order
	claims := jwt.ExtractClaims(c)

	// Get data order
	database.DBConn.
		Where("phone = ?", claims["phone"]).
		Preload("Mitra").
		Preload("Customer").
		Order("id desc").
		Find(&orders)
	c.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "data": orders})
}

func LastOrder(c *gin.Context) {
	customerID, _ := strconv.Atoi(c.Params.ByName("customerId"))
	var orders []database.Order

	// Get data order
	database.DBConn.
		Where("customer_id = ?", customerID).
		Preload("Mitra").
		Preload("Customer").
		Order("id desc").
		Find(&orders)
	c.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "data": orders})
}
