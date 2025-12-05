package order

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"strconv"
	"time"

	log "xpdisi.id/api/log"

	"github.com/gin-gonic/gin"
	"github.com/midtrans/midtrans-go"
	"github.com/shopspring/decimal"
	"xpdisi.id/api/database"
	"xpdisi.id/api/handler/payment"
)

func (u *Order) AddOrderScanSandbox(c *gin.Context) {
	mitraID := c.Param("mitraId")

	var form database.Order

	if err := c.ShouldBind(&form); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get Poli Detail to catch mitra farmasi ID
	var poli database.MitraFarmasiPoli
	u.db.Where("id = ?", form.MitraFarmasiPoliID).Find(&poli)

	var mitra database.Mitra
	u.db.Where("id = ?", mitraID).Find(&mitra)

	defer func() {
		// If status is preprocess and paid is true, then this is a new order
		// Send notification in async via redi
		log.Info("Mitra: IsNotificationEnabled: " + strconv.FormatBool(mitra.IsNotificationEnabled))
		if mitra.IsNotificationEnabled && c.Query("status") == "preprocess" && c.Query("paid") == "true" {
			log.Info("Sending new-order notification to redis")
			go func() {
				// mfid is Mitra ID + Farmasi ID
				mfid := strconv.Itoa(*form.MitraID) + "_" + strconv.Itoa(poli.MitraFarmasiID)
				err := u.redis.Publish(c, "xpdisi", "{\"id\":\""+mfid+"\", \"event\":\"new-order\"}")
				if err != nil {
					log.Error(err)
				}
			}()
		}
	}()

	// Get detail region
	// if form.ProvinceID != nil {
	// 	var province database.Province
	// 	u.db.Where("id = ?", form.ProvinceID).Find(&province)
	// 	form.ProvinceName = province.Name
	// }
	// if form.RegencyID != nil {
	// 	var regency database.Regency
	// 	u.db.Where("id = ?", form.RegencyID).Find(&regency)
	// 	form.RegencyName = regency.Name
	// }
	// if form.DistrictID != nil {
	// 	var district database.District
	// 	u.db.Where("id = ?", form.DistrictID).Find(&district)
	// 	form.DistrictName = district.Name
	// }
	// if form.VillageID != nil {
	// 	var village database.Village
	// 	u.db.Where("id = ?", form.VillageID).Find(&village)
	// 	form.VillageName = village.Name
	// }

	var price decimal.Decimal
	var priceCourier decimal.Decimal

	if mitra.IsTiering {
		// Get distance from coordinate
		if form.MitraTierID != nil && *form.MitraTierID != 0 {
			tierId := strconv.Itoa(*form.MitraTierID)
			// Get detail tier
			var tier database.MitraTier
			u.db.Where("id = ?", tierId).Find(&tier)
			price = tier.Price
			priceCourier = tier.PriceCourier
			form.MitraProductID = nil
		} else {
			// Check distance over mitra distance max
			if form.Distance > mitra.DistanceMax {
				price = mitra.PriceMax
				priceCourier = mitra.PriceCourierMax
				form.MitraProductID = nil
				form.MitraTierID = nil
			}
		}
		if mitra.IsFare {
			price = decimal.NewFromFloat(GetStoredFinalPrice())
			priceCourier = mitra.PriceCourierMax
			form.MitraProductID = nil
			form.MitraTierID = nil
			form.IsExpress = true
		}
	} else {
		productId := strconv.Itoa(*form.MitraProductID)
		// Get detail product with required fields in a single query
		var prod database.MitraProduct
		u.db.Where("id = ?", productId).Select("id, price, price_kurir").First(&prod)

		// Check if a product was found
		price = prod.Price
		priceCourier = prod.PriceKurir
		form.MitraTierID = nil
	}
	tokenPayment := ""
	if err := u.db.Create(&form).Error; err != nil {
		log.Error("=== Create order failed ===")
		log.Error(err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	} else {
		now := time.Now()
		tanggal := fmt.Sprintf("%02d%02d%02d", now.Year()%100, now.Month(), now.Day())
		var number = fmt.Sprintf("%010d", form.ID)
		resi := tanggal + number
		obj := make(map[string]interface{})
		obj["Resi"] = resi
		obj["MitraID"] = mitraID
		obj["MitraFarmasiID"] = poli.MitraFarmasiID
		obj["ProductPrice"] = form.ProductPrice
		obj["CourierPrice"] = priceCourier
		// obj["ProvinceID"] = mitra.ProvinceID

		// Generate payment token
		var midtransError *midtrans.Error
		token, midtransError := payment.MidtransCreatePayment(resi, price, form.Name, form.Phone)
		if midtransError != nil {
			log.Error("Payment failed")
			c.JSON(http.StatusBadRequest, gin.H{"error": midtransError})
			return
		}

		obj["PaymentToken"] = token

		err = u.db.Model(&database.Order{}).Where("id = ?", form.ID).Updates(&obj).Error
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		tokenPayment = token
	}

	order := CustomerCheckExpress(form.Phone)
	if order == false {
		customer := database.Customer{
			RefNo:    form.RefNo,
			Fullname: form.Name,
			Phone:    form.Phone,
			// Address:  form.Address,
			// ProvinceID:        &mitra.ProvinceID,
			// RegencyID:         form.RegencyID,
			// DistrictID:        form.DistrictID,
			// VillageID:         form.VillageID,
			Benchmark:         form.Benchmark,
			LocationAddress:   form.LocationAddress,
			LocationLatitude:  form.LocationLatitude,
			LocationLongitude: form.LocationLongitude,
			Password:          "",
		}

		err := database.DBConn.Create(&customer).Error
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
	}

	c.JSON(200, gin.H{
		"message": "Order added successfully",
		"data":    tokenPayment,
	})

	// post to external api
	if mitra.APMLink != "" {
		go func() {
			// post to external api
			client := &http.Client{}
			req, err := http.NewRequest("POST", mitra.APMLink, nil)
			if err != nil {
				log.Error("Failed to create request: " + err.Error())
				return
			}

			// Add tokenPayment to the request parameters
			req.Header.Set("Content-Type", "application/json")
			body := map[string]string{"paymentToken": tokenPayment}
			jsonBody, err := json.Marshal(body)
			if err != nil {
				log.Error("Failed to marshal JSON: " + err.Error())
				return
			}
			req.Body = ioutil.NopCloser(bytes.NewBuffer(jsonBody))

			resp, err := client.Do(req)
			if err != nil {
				log.Error("Failed to post to external API: " + err.Error())
				return
			}
			defer resp.Body.Close()

			if resp.StatusCode != http.StatusOK {
				log.Error("External API returned non-OK status: " + resp.Status)
			}

		}()
	}
}

func CustomerCheckSandBox(phone string) bool {
	var count int64
	database.DBConn.
		Table("customers c").
		Where("c.phone = ?", phone).
		Count(&count)

	return count > 0
}
