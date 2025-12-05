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

type acceptedOrderBody struct {
	ID []int `json:"id" binding:"required"`
}

func (u *Order) AcceptedOrder(c *gin.Context) {
	var form acceptedOrderBody
	if err := c.ShouldBind(&form); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	now := time.Now()
	data := database.Order{
		Accepted:     true,
		AcceptedDate: &now,
		Status:       "assigned",
		AssignedDate: &now,
	}

	// Update status tasked on order
	var orders []database.Order
	database.DBConn.Where("id IN ?", form.ID).Preload("Mitra").Preload("Mitra.Integrator").Find(&orders)

	if err := u.db.Model(orders).Updates(data).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	log.Info("Total orders received: %d" + strconv.Itoa(len(orders)))
	for _, item := range orders {
		log.Info("Order ID: %d, Phone: %s, Resi: %s" + item.Phone + item.Resi)
	}

	c.JSON(200, gin.H{
		"message": "Accepted successfully",
	})

	// whatsapp notification
	sentPhones := make(map[string]bool) // Menyimpan nomor yang sudah dikirim
	no := 0
	for _, item := range orders {
		if sentPhones[item.Phone] {
			continue // Lewati jika nomor sudah dikirim
		}
		sentPhones[item.Phone] = true // Tandai nomor sudah dikirim
		no++

		log.Info("no= " + strconv.Itoa(no) + " - Sent to whatsapp= " + item.Phone)
		if item.Phone != "" && item.Resi != "" {
			msg := `Update status pengiriman paket anda dengan nomor Resi ` + item.Resi + ` saat ini baru diterima dari Farmasi dan saat ini masih dalam proses pengemasan.
Setelah pengemasan akan segera ditugaskan ke kurir

*Untuk mendapatkan update pengiriman berikutnya, silakan balas pesan ini dengan Ketik:*
*"YA"*
`
			if item.Mitra.PackagingMessage != "" {
				first := strings.Replace(item.Mitra.PackagingMessage, "code", item.Resi, -1)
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

	// Send to webhook integrator
	go func() {
		for _, item := range orders {
			if item.Mitra.Integrator.Webhook != "" {
				// convert ID to int64
				id := int64(item.ID)
				err := notification.SendWebhookNotification(item.Mitra.Integrator.Webhook, id, item.Status, "Order telah diterima farmasi")
				if err != nil {
					log.Error(err)
				}
			}

		}
	}()

	absent := "absent"

	// Add activity
	claims := jwt.ExtractClaims(c)
	database.AddActivity(
		claims["username"].(string),
		absent,
		c,
	)

}
