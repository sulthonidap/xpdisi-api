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

type handoverOrderIntegratorBody struct {
	ID     []int  `json:"id" binding:"required"`
	Status string `json:"status"`
}

type handoverOrderIntegratorResponse struct {
	ID          int       `json:"id"`
	Resi        string    `json:"resi"`
	Name        string    `json:"name"`
	Status      string    `json:"status"`
	ProcessDate time.Time `json:"process_date"`
	NoVisit     string    `json:"no_visit"`
	DeliveryNo  string    `json:"delivery_no"`
}

func (u *Order) HandoverOrderIntegrator(c *gin.Context) {
	var form handoverOrderIntegratorBody
	if err := c.ShouldBind(&form); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  http.StatusBadRequest,
			"message": "Invalid request body",
			"error":   err.Error(),
		})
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
	err := u.db.Where("id IN ?", form.ID).
		Preload("Mitra").
		Preload("Mitra.Integrator").
		Preload("MitraProduct").
		Preload("MitraProduct.Product").
		Find(&orders).Error

	if err != nil {
		log.Error("Failed to fetch orders: " + err.Error())
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  http.StatusInternalServerError,
			"message": "Failed to fetch orders",
			"error":   err.Error(),
		})
		return
	}

	if len(orders) == 0 {
		c.JSON(http.StatusNotFound, gin.H{
			"status":  http.StatusNotFound,
			"message": "No orders found with provided IDs",
		})
		return
	}

	// Update orders
	if err := u.db.Model(orders).Updates(data).Error; err != nil {
		log.Error("Failed to update orders: " + err.Error())
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  http.StatusBadRequest,
			"message": "Failed to update orders",
			"error":   err.Error(),
		})
		return
	}

	// Prepare response data
	var responseData []handoverOrderIntegratorResponse
	for _, order := range orders {
		responseData = append(responseData, handoverOrderIntegratorResponse{
			ID:         int(order.ID),
			Resi:       order.Resi,
			Name:       order.Name,
			Status:     order.Status,
			NoVisit:    order.NoVisit,
			DeliveryNo: order.DeliveryNo,
		})
	}

	// Send success response
	c.JSON(http.StatusOK, gin.H{
		"status":  http.StatusOK,
		"message": "Orders handover successfully",
		"data": gin.H{
			"updated_orders": len(orders),
			"handover_date":  now.Format("2006-01-02 15:04:05"),
			"status":         form.Status,
			"orders":         responseData,
		},
	})

	// Send to webhook mitra (async)
	go func() {
		for _, item := range orders {
			if item.Mitra.Integrator.Webhook != "" {
				id := int64(item.ID)
				err := notification.SendWebhookNotification(
					item.Mitra.Integrator.Webhook,
					id,
					item.Status,
					"Order sedang diproses",
				)
				if err != nil {
					log.Error("Webhook notification failed: " + err.Error())
				}
			}
		}
	}()

	// Send whatsapp notification (async)
	go func() {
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
					log.Error("WhatsApp notification failed: " + err.Error())
				}
				time.Sleep(3 * time.Second)
			}
		}
	}()
}
