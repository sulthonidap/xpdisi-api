package order

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"xpdisi.id/api/database"
)

type changeCourierBody struct {
	UserID int   `json:"userId"`
	ID     []int `json:"id"`
}

func (u *Order) ChangeCourier(c *gin.Context) {
	var form changeCourierBody

	if err := c.ShouldBind(&form); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Update or change user ID on order
	u.db.Model(&database.Order{}).
		Where("id IN ?", form.ID).
		Update("user_id", form.UserID)

	c.JSON(http.StatusOK, gin.H{
		"message": "Courier changed",
	})
}
