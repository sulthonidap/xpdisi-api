package order

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	log "xpdisi.id/api/log"

	"github.com/gin-gonic/gin"
	"xpdisi.id/api/database"
	"xpdisi.id/api/handler/notification"
)

type paidOrderBody struct {
	ID []int `json:"id" binding:"required"`
}

func (u *Order) PaidOrder(c *gin.Context) {
	var form paidOrderBody
	if err := c.ShouldBind(&form); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	now := time.Now()
	data := database.Order{
		IsPaid:      true,
		PaymentDate: &now,
	}

	var orders []database.Order
	database.DBConn.Where("id IN ?", form.ID).Preload("Mitra").Find(&orders)

	// Update status payment
	if err := u.db.Model(orders).Updates(data).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, gin.H{
		"message": "Updated successfully",
	})

	// Send whatsapp notification
	go func() {
		for _, item := range orders {
			if item.Phone != "" && item.Resi != "" {
				msg := `Hai Sobat Xpdisi! Terima kasih telah memilih kami.
Pesan awal ini sebagai bukti pembayaran telah kami terima.
Paket Anda dengan Resi ` + item.Resi + ` dapat di pantau dengan login di app.xpdisi.id/login.

*Untuk mendapatkan update pengiriman secara real-time, membalas pesan ini dengan Ketik:*
*"YA"*

Selamat menikmati layanan kami!`

				if item.Mitra.CashMessage != "" {
					first := strings.Replace(item.Mitra.CashMessage, "code", item.Resi, -1)
					second := strings.Replace(first, "name", item.Name, -1)
					msg = strings.Replace(second, "mitra", item.Mitra.Name, -1)
				}

				err := notification.SendWhatsappNotification(msg, item.Phone, item.Mitra.WhatsappID)
				if err != nil {
					log.Error(err)
				}

				time.Sleep(3 * time.Second)
			}

			// Get Farmasi from item.MitraFarmasiPoliID
			var poli database.MitraFarmasiPoli
			u.db.Where("id = ?", item.MitraFarmasiPoliID).Find(&poli)

			var mitra database.Mitra
			u.db.Where("id = ?", item.MitraID).Find(&mitra)

			// If status is preprocess and paid is true, then this is a new order
			// Send notification in async via redi
			log.Info("Mitra: IsNotificationEnabled: " + strconv.FormatBool(mitra.IsNotificationEnabled))
			if mitra.IsNotificationEnabled {
				log.Info("Sending new-order notification to redis")
				// mfid is Mitra ID + Farmasi ID
				mfid := strconv.Itoa(*item.MitraID) + "_" + strconv.Itoa(poli.MitraFarmasiID)
				err := u.redis.Publish(c, "xpdisi", "{\"id\":\""+mfid+"\", \"event\":\"new-order\"}")
				if err != nil {
					log.Error(err)
				}
			}

		}
	}()

}
