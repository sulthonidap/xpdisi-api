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

type pendingOrderBody struct {
	ID     []int  `json:"id" binding:"required"`
	Reason string `json:"reason"`
}

func (u *Order) PendingOrder(c *gin.Context) {
	var form pendingOrderBody
	if err := c.ShouldBind(&form); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	now := time.Now()
	data := map[string]interface{}{
		"IsPending":       true,
		"IsPendingReason": form.Reason,
		"PendingDate":     &now,
		"Sending":         false,
	}

	var orders []database.Order
	database.DBConn.Where("id IN ?", form.ID).Preload("Mitra").Preload("Mitra.Integrator").Find(&orders)

	// Update order has pending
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
				err := notification.SendWebhookNotification(item.Mitra.Integrator.Webhook, id, item.Status, "Order saat ini status pending, karena "+form.Reason)
				if err != nil {
					log.Error(err)
				}
			}
		}
	}()

	// Send whatsapp notification
	for _, item := range orders {
		if item.Phone != "" && item.Resi != "" {
			msg := `Update status pengiriman paket anda dengan nomor Resi ` + item.Resi + ` saat ini status pending, karena ` + form.Reason
			if item.Mitra.PendingMessage != "" {
				first := strings.Replace(item.Mitra.PendingMessage, "code", item.Resi, -1)
				second := strings.Replace(first, "name", item.Name, -1)
				third := strings.Replace(second, "reason", form.Reason, -1)
				msg = strings.Replace(third, "mitra", item.Mitra.Name, -1)
			}
			err := notification.SendWhatsappNotification(msg, item.Phone, item.Mitra.WhatsappID)
			if err != nil {
				log.Error(err)
			}
			time.Sleep(3 * time.Second)
		}
	}
}
