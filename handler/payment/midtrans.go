package payment

import (
	b64 "encoding/base64"
	"encoding/json"
	"io/ioutil"
	"net/http"
	"strconv"
	"strings"
	"time"

	log "xpdisi.id/api/log"

	"github.com/gin-gonic/gin"
	"github.com/midtrans/midtrans-go"
	"github.com/midtrans/midtrans-go/snap"
	"github.com/redis/go-redis/v9"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
	"xpdisi.id/api/database"
	"xpdisi.id/api/handler/notification"
	"xpdisi.id/api/helper"
)

type Payment struct {
	redis *redis.Client
	db    *gorm.DB
}

func NewPayment(redis *redis.Client, db *gorm.DB) *Payment {
	return &Payment{
		redis: redis,
		db:    db,
	}
}

// Midtrans API
const DEFAULT_API_MIDTRANS = "https://api.midtrans.com/v2/"
const DEFAULT_API_MIDTRANS_SB = "https://api.sandbox.midtrans.com/v2/"

func MidtransCreatePayment(resi string, price decimal.Decimal, cname string, cphone string) (string, *midtrans.Error) {
	key := helper.GetEnv("MIDTRANS_SERVERKEY", "")
	host := midtrans.Sandbox
	if helper.GetEnv("MODE", "dev") == "prod" {
		host = midtrans.Production
	}

	// 1. Initiate Snap client
	log.Info("Midtrans host: " + string(host))
	log.Info("Midtrans key: " + key)
	var s snap.Client
	s.New(key, host)
	// Use to midtrans.Production if you want Production Environment (accept real transaction).

	// 2. Initiate Snap request param
	req := &snap.Request{
		TransactionDetails: midtrans.TransactionDetails{
			OrderID:  resi,
			GrossAmt: price.IntPart(),
		},
		CustomerDetail: &midtrans.CustomerDetails{
			FName: cname,
			Phone: cphone,
		},
	}

	// 3. Execute request create Snap transaction to Midtrans Snap API
	snapResp, err := s.CreateTransaction(req)
	return snapResp.Token, err
}

type notificationResp struct {
	Fraud_status       string
	Transaction_type   string
	Transaction_time   string
	Transaction_status string
	Transaction_id     string
	Status_message     string
	Status_code        string
	Signature_key      string
	Settlement_time    string
	Payment_type       string
	Order_id           string
	Merchant_id        string
	Issuer             string
	Gross_amount       string
	Currency           string
	Acquirer           string
}

func (p *Payment) MidtransCallback(c *gin.Context) {
	// Read post data
	body, err := ioutil.ReadAll(c.Request.Body)
	if err != nil {
		log.Error("Failed to read the data")
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	strBody := string(body)
	var notificationData notificationResp
	if err := json.Unmarshal([]byte(strBody), &notificationData); err != nil {
		log.Error("Failed to read the data")
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if (notificationData.Transaction_status == "settlement") || (notificationData.Transaction_status == "capture") {
		MidtransSetStatus(notificationData.Order_id, c, p)

		// Get detail order
		var order database.Order
		database.DBConn.
			Where("id = ?", notificationData.Order_id).
			Find(&order)

	}

}

type virtualNumResp struct {
	Va_number string
	Bank      string
}

type statusResp struct {
	Va_numbers         []*virtualNumResp
	Payment_type       string
	Bill_key           string
	Biller_code        string
	Transaction_time   string
	Gross_amount       string
	Currency           string
	Order_id           string
	Signature_key      string
	Status_code        string
	Transaction_id     string
	Transaction_status string
	Fraud_status       string
	Settlement_time    string
	Status_message     string
	Merchant_id        string
	Issuer             string
	Acquirer           string
}

func MidtransSetStatus(resi string, c *gin.Context, p *Payment) {
	key := helper.GetEnv("MIDTRANS_SERVERKEY", "")
	midtrans := helper.GetEnv("API_MIDTRANS_URL", DEFAULT_API_MIDTRANS_SB)
	if helper.GetEnv("MODE", "dev") == "prod" {
		midtrans = helper.GetEnv("API_MIDTRANS_URL", DEFAULT_API_MIDTRANS)
	}
	addr := midtrans + resi + "/status"

	req, _ := http.NewRequest(http.MethodGet, addr, nil)
	auth := b64.StdEncoding.EncodeToString([]byte(key + ":"))
	req.Header.Add("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Add("Authorization", "Basic "+auth)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()

	body, _ := ioutil.ReadAll(resp.Body)

	strBody := string(body)
	var statusData statusResp
	if err := json.Unmarshal([]byte(strBody), &statusData); err != nil {
		log.Error("Failed to read the data")
		return
	}

	vaBank := ""
	PaymentType := statusData.Payment_type
	if PaymentType == "qris" {
		PaymentType = PaymentType + " " + statusData.Acquirer
	}
	if statusData.Va_numbers != nil {
		PaymentType = "Virtual Account " + statusData.Va_numbers[0].Bank
		vaBank = statusData.Va_numbers[0].Va_number
	}

	pDate := time.Now()

	// Update status payment
	var order database.Order
	database.DBConn.Where("resi = ?", resi).Preload("Mitra").Find(&order)

	// Send whatsapp notification
	go func() {
		if order.Phone != "" && order.Resi != "" {
			msg := `Hai Sobat Xpdisi! Terima kasih telah memilih kami.
Pesan awal ini sebagai bukti pembayaran telah kami terima.
Paket Anda dengan Resi ` + order.Resi + ` dapat di pantau dengan login di app.xpdisi.id/login.

*Untuk mendapatkan update pengiriman secara real-time, membalas pesan ini dengan Ketik:*
*"YA"*

Selamat menikmati layanan kami!`

			if order.Mitra.CashlessMessage != "" {
				first := strings.Replace(order.Mitra.CashlessMessage, "code", order.Resi, -1)
				second := strings.Replace(first, "name", order.Name, -1)
				msg = strings.Replace(second, "mitra", order.Mitra.Name, -1)
			}

			err := notification.SendWhatsappNotification(msg, order.Phone, order.Mitra.WhatsappID)
			if err != nil {
				log.Error(err)
			}
		}

		var mitra database.Mitra
		database.DBConn.Where("id = ?", order.MitraID).Find(&mitra)

		// If status is preprocess and paid is true, then this is a new order
		// Send notification in async via redi
		log.Info("Mitra: IsNotificationEnabled: " + strconv.FormatBool(mitra.IsNotificationEnabled))
		if mitra.IsNotificationEnabled {
			log.Info("Sending new-order notification to redis")
			err := p.redis.Publish(c, "xpdisi", "{\"id\":\""+strconv.Itoa(*order.MitraID)+"\", \"event\":\"new-order\"}")
			if err != nil {
				log.Error(err)
			}
		}

	}()
	err = database.DBConn.Model(&order).Updates(database.Order{
		PaymentDate: &pDate,
		PaymentType: &PaymentType,
		VABank:      vaBank,
		IsPaid:      true,
	}).Error

	if err != nil {
		log.Error(err)
		panic(err)
	}

}
