package order

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	log "xpdisi.id/api/log"

	jwt "github.com/appleboy/gin-jwt/v2"
	"github.com/gin-gonic/gin"
	"xpdisi.id/api/database"
	"xpdisi.id/api/handler/notification"
)

type cancelOrderBody struct {
	ID         int    `json:"id" binding:"required" form:"id"`
	VoidReason string `json:"voidReason" form:"voidReason"`
}

func (u *Order) CancelOrder(c *gin.Context) {
	var form cancelOrderBody
	if err := c.ShouldBind(&form); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get current time
	now := time.Now()

	data := database.Order{
		IsVoid:     true,
		VoidReason: form.VoidReason,
		VoidedAt:   &now,
	}

	// Update status tasked on order
	var order database.Order
	database.DBConn.Where("id = ?", form.ID).First(&order)

	if err := u.db.Model(order).Updates(data).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, gin.H{
		"message": "Order canceled successfully",
	})

	// whatsapp notification
	go func() {
		if order.Phone != "" && order.Resi != "" {
			msg := `Pembatalan status pengiriman paket anda dengan nomor Resi ` + order.Resi + ` berhasil.`
			if order.Mitra.PackagingMessage != "" {
				first := strings.Replace(order.Mitra.PackagingMessage, "code", order.Resi, -1)
				second := strings.Replace(first, "name", order.Name, -1)
				msg = strings.Replace(second, "mitra", order.Mitra.Name, -1)
			}
			err := notification.SendWhatsappNotification(msg, order.Phone, order.Mitra.WhatsappID)
			if err != nil {
				log.Error(err)
			}
			time.Sleep(3 * time.Second)
		}
	}()

	absent := "void order ID=" + strconv.Itoa(form.ID)

	// Add activity
	claims := jwt.ExtractClaims(c)
	database.AddActivity(
		claims["username"].(string),
		absent,
		c,
	)

}
