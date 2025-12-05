package order

import (
	"net/http"
	"strings"
	"time"

	log "xpdisi.id/api/log"

	"github.com/gin-gonic/gin"
	"xpdisi.id/api/database"
	"xpdisi.id/api/handler/notification"
)

type sendingOrderBody struct {
	ID []int `json:"id" binding:"required"`
}

func (u *Order) SendingOrder(c *gin.Context) {
	var form sendingOrderBody
	if err := c.ShouldBind(&form); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get today time
	now := time.Now()

	// Update order on delivery
	data := map[string]interface{}{
		"Sending":     true,
		"SendingDate": &now,
		"IsPending":   false,
	}

	var orders []database.Order
	database.DBConn.Where("id IN ?", form.ID).Preload("Mitra").Preload("Mitra.Integrator").Find(&orders)

	if err := u.db.Model(orders).Updates(data).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, gin.H{
		"message": "Updated successfully",
	})

	// Send to webhook mitra
	go func() {
		for _, item := range orders {
			if item.Mitra.Integrator.Webhook != "" {
				// convert ID to int64
				id := int64(item.ID)
				err := notification.SendWebhookNotification(item.Mitra.Integrator.Webhook, id, item.Status, "Order sedang dikirim")
				if err != nil {
					log.Error(err)
				}
			}
		}
	}()

	// Send whatsapp notification
	go func() {
		for _, item := range orders {
			if item.Phone != "" && item.Resi != "" {
				msg := `Update status pengiriman paket anda dengan nomor Resi ` + item.Resi + ` kurir dalam perjalanan ke lokasi, kurang lebih akan sampai dalam 1 jam ke depan.
				
*Untuk mendapatkan update pengiriman berikutnya, silakan balas pesan ini dengan Ketik:*
*"YA"*

*Mohon WA Anda tetap aktif untuk memudahkan komunikasi kurir kami*`
				if item.Mitra.SendingMessage != "" {
					first := strings.Replace(item.Mitra.SendingMessage, "code", item.Resi, -1)
					second := strings.Replace(first, "name", item.Name, -1)
					msg = strings.Replace(second, "mitra", item.Mitra.Name, -1)
				}
				err := notification.SendWhatsappNotification(msg, item.Phone, item.Mitra.WhatsappID)
				if err != nil {
					log.Error(err)
				}
				time.Sleep(3 * time.Second)
			}
		}
	}()
}
