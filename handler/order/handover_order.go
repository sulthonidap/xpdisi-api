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

type handoverOrderBody struct {
	ID     []int  `json:"id" binding:"required"`
	Status string `json:"status"`
}

func (u *Order) HandoverOrder(c *gin.Context) {
	var form handoverOrderBody
	if err := c.ShouldBind(&form); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get today timer
	now := time.Now()

	// Update process status on order
	data := database.Order{
		Handover:     true,
		HandoverDate: &now,
		Status:       form.Status,
		ProcessDate:  &now,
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
				err := notification.SendWebhookNotification(item.Mitra.Integrator.Webhook, id, item.Status, "Order sedang diproses")
				if err != nil {
					log.Error(err)
				}
			}
		}
	}()

	// Send whatsapp notification
	for _, item := range orders {
		if item.Phone != "" && item.Resi != "" {
			msg := `Update status pengiriman paket anda dengan nomor Resi ` + item.Resi + ` saat ini sudah selesai di Farmasi akan akan segera kami kemas.

*Untuk mendapatkan update pengiriman berikutnya, silakan balas pesan ini dengan Ketik:*
*"YA"*`
			if item.Mitra.PharmacyMessage != "" {
				first := strings.Replace(item.Mitra.PharmacyMessage, "code", item.Resi, -1)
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
}
