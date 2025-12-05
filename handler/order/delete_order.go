package order

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"xpdisi.id/api/database"
)

func (u *Order) DeleteOrder(c *gin.Context) {
	id := c.Param("orderId")

	u.db.Exec("DELETE FROM orders WHERE id = ?", id)

	// Delete data order
	err := u.db.Unscoped().Delete(database.Order{}, "id = ?", id).Error
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Order deleted successfully",
	})
}
