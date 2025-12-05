package order

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"xpdisi.id/api/database"
)

// PaymentRequest digunakan untuk validasi request JSON
type PaymentRequest struct {
	ID           int    `json:"id" binding:"required"`
	PaymentToken string `json:"paymentToken" binding:"required"`
	ProductPrice int    `json:"productPrice" binding:"required"`
}

// BillAcceptorPayment memproses pembayaran melalui Bill Acceptor

func (u *Order) BillAcceptorPayment(c *gin.Context) {

	var req PaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	// Cari order berdasarkan ID atau PaymentToken
	var order database.Order
	if err := database.DBConn.Where("id = ? OR payment_token = ?", req.ID, req.PaymentToken).First(&order).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Order not found"})
		return
	}

	// Cek apakah sudah dibayar
	if order.IsPaid {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Payment already completed"})
		return
	}

	// Cek apakah harga sesuai
	if req.ProductPrice < int(order.ProductPrice.IntPart()) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Insufficient payment"})
		return
	}

	// Update status pembayaran
	now := time.Now()
	order.IsPaid = true
	order.PaymentDate = &now

	if err := database.DBConn.Save(&order).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update payment status"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":      "Payment successful",
		"payment date": order.PaymentDate.Format("2006-01-02 15:04:05"),
	})
}
