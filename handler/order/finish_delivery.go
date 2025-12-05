package order

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	log "xpdisi.id/api/log"

	jwt "github.com/appleboy/gin-jwt/v2"
	"github.com/gin-gonic/gin"
	"xpdisi.id/api/database"
	"xpdisi.id/api/handler/notification"
)

type courierInfo struct {
	UserID    uint
	RegencyID uint
}

type finishDeliveryForm struct {
	Photo             string `form:"photo"`
	Reason            string `form:"reason"`
	Status            string `form:"status"`
	Description       string `form:"description"`
	Latitude          string `form:"latitude"`
	Longitude         string `form:"longitude"`
	PODDate           string `form:"poddate"`
	CoordinateAddress string `form:"coordinateaddress"`
}

func (u *Order) FinishDelivery(c *gin.Context) {
	orderId := c.Param("orderId")

	var form finishDeliveryForm
	if err := c.ShouldBind(&form); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	claims := jwt.ExtractClaims(c)

	// Get data courier
	var courier courierInfo
	u.db.Raw(`
	SELECT
		u.id user_id,
		m.regency_id
	FROM users u
	LEFT JOIN mitras m ON m.id = u.mitra_id
	WHERE
		u.role = 'kurir' AND
		u.active = 1 AND
		u.id = ?
	LIMIT 1
	`, claims["id"]).Scan(&courier)

	// Update finish status on order
	var order database.Order
	u.db.Where("id = ?", orderId).Preload("Mitra").Preload("Mitra.Integrator").Find(&order)

	if form.Status == "delivered" && order.Status == "pickup" {
		order.Status = "delivered"
		order.Sending = false
		order.IsPending = false
	}
	if form.Status == "returned" && order.Status == "pickup" {
		order.Status = "returned"
		order.Sending = false
		order.IsPending = false
	}

	var submitNow time.Time
	if form.Status == "returned" || form.Status == "delivered" {
		submitNow = time.Now()
		// submitNow.Format("2006-01-02 15:04:00 -0700 MST")
		order.FinishDate = &submitNow
	}
	err := u.db.Save(&order).Error

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if form.Photo != "" {
		order.Photo = form.Photo
	}
	if form.Reason != "" {
		order.Reason = form.Reason
	}
	if form.Description != "" {
		order.Description = form.Description
	}
	if form.Latitude != "" {
		order.Latitude = form.Latitude
	}
	if form.Longitude != "" {
		order.Longitude = form.Longitude
	}
	if form.CoordinateAddress != "" {
		order.CoordinateAddress = form.CoordinateAddress
	}
	if form.PODDate != "" {
		parsedPODDate, err := time.Parse("2006-01-02 15:04:05", form.PODDate)
		if err != nil {
			fmt.Println("Error parsing PODDate:", err)
		}
		order.PODDate = &parsedPODDate
	}

	err = u.db.Save(&order).Error

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Update Route Planning jika order ada dalam rencana rute
	go func() {
		// Cek apakah order ada dalam route plan item
		var routePlanItem database.RoutePlanItem
		err := u.db.Where("order_id = ?", orderId).First(&routePlanItem).Error
		if err == nil {
			// Update status di route plan item
			routePlanItem.Status = form.Status
			routePlanItem.UpdatedAt = time.Now()
			if form.Status == "delivered" || form.Status == "returned" {
				routePlanItem.ActualTime = &submitNow
			}
			u.db.Save(&routePlanItem)

			// Update route plan progress
			routeProgress := database.RouteProgress{
				RoutePlanItemID: int(routePlanItem.ID),
				Status:          form.Status,
				Latitude:        form.Latitude,
				Longitude:       form.Longitude,
				Address:         form.CoordinateAddress,
				Timestamp:       time.Now(),
				Notes:           "Updated via /order/finish endpoint",
			}
			u.db.Create(&routeProgress)
		}
	}()

	// Activity log
	database.AddActivity(claims["username"].(string), "Update order delivery: "+orderId, c)

	c.JSON(http.StatusOK, gin.H{
		"message": "Order updated successfully",
	})

	// Send whatsapp notification
	if form.Status == "delivered" && order.Phone != "" && order.Resi != "" {
		// Send to webhook mitra
		go func() {
			id := int64(order.ID)
			err := notification.SendWebhookNotification(order.Mitra.Integrator.Webhook, id, order.Status, "Order telah diterima")
			if err != nil {
				log.Error(err)
			}
		}()

		go func() {
			msg := `Hai sobat Xpdisi, terima kasih telah mempercayakan pengiriman kepada kami, paket Anda dengan nomor Resi ` + order.Resi + ` telah diterima.

Jika berkenan memberi penilaian dari 1-5 bintang, silakan *balas pesan ini dengan angka bintangnya*.

Jangan lupa untuk menggunakan layanan kami pada kunjungan berikutnya.
Salam Sehat`
			if order.Mitra.FinishMessage != "" {
				first := strings.Replace(order.Mitra.FinishMessage, "code", order.Resi, -1)
				second := strings.Replace(first, "name", order.Name, -1)
				msg = strings.Replace(second, "mitra", order.Mitra.Name, -1)
			}
			err := notification.SendWhatsappNotification(msg, order.Phone, order.Mitra.WhatsappID)
			if err != nil {
				log.Error(err)
			}
			time.Sleep(3 * time.Second)
		}()
	}
	if form.Status == "returned" && order.Phone != "" && order.Resi != "" {
		// Send to webhook mitra
		go func() {
			id := int64(order.ID)
			err := notification.SendWebhookNotification(order.Mitra.Integrator.Webhook, id, order.Status, "Order dikembalikan, karena "+form.Reason)
			if err != nil {
				log.Error(err)
			}
		}()

		// Send to whatsapp
		go func() {
			msg := `Hai sobat Xpdisi, terima kasih telah mempercayakan pengiriman kepada kami, paket Anda dengan nomor Resi ` + order.Resi + ` dikembalikan karena ` + form.Reason + `, untuk informasi selanjutnya dapat menghubungi call center.`
			err := notification.SendWhatsappNotification(msg, order.Phone, order.Mitra.WhatsappID)
			if err != nil {
				log.Error(err)
			}
			time.Sleep(3 * time.Second)
		}()
	}
}
