package order

import (
	"fmt"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/midtrans/midtrans-go"
	"xpdisi.id/api/database"
	"xpdisi.id/api/handler/payment"
)

func (u *Order) AddOrderScanLab(c *gin.Context) {
	mitraID := c.Param("mitraId")

	var form database.Order

	if err := c.ShouldBind(&form); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var mitra database.Mitra
	u.db.Where("id = ?", mitraID).Find(&mitra)

	defer func() {
		// If status is preprocess and paid is true, then this is a new order
		// Send notification in async via redi
		log.Println("Mitra: IsNotificationEnabled: ", mitra.IsNotificationEnabled)
		if mitra.IsNotificationEnabled && c.Query("status") == "preprocess" && c.Query("paid") == "true" {
			log.Println("Sending new-order notification to redis")
			go func() {
				err := u.redis.Publish(c, "xpdisi", "{\"id\":\""+mitraID+"\", \"event\":\"new-order\"}")
				if err != nil {
					log.Println(err)
				}
			}()
		}
	}()

	// Get detail region
	if form.ProvinceID != nil {
		var province database.Province
		u.db.Where("id = ?", form.ProvinceID).Find(&province)
		form.ProvinceName = province.Name
	}
	if form.RegencyID != nil {
		var regency database.Regency
		u.db.Where("id = ?", form.RegencyID).Find(&regency)
		form.RegencyName = regency.Name
	}
	if form.DistrictID != nil {
		var district database.District
		u.db.Where("id = ?", form.DistrictID).Find(&district)
		form.DistrictName = district.Name
	}
	if form.VillageID != nil {
		var village database.Village
		u.db.Where("id = ?", form.VillageID).Find(&village)
		form.VillageName = village.Name

	}
	var prod database.MitraProduct
	u.db.Where("id = ?", form.MitraProductID).Find(&prod)
	tokenPayment := ""
	var dataSent []map[string]interface{}

	if err := u.db.Create(&form).Error; err != nil {
		log.Println(err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	} else {
		dataSent = append(dataSent, map[string]interface{}{
			"refNo": form.RefNo,
		})

		var number = fmt.Sprintf("%010d", form.ID)
		var resi = form.Resi + number
		obj := make(map[string]interface{})
		obj["Resi"] = resi
		obj["MitraID"] = mitraID
		obj["ProductPrice"] = prod.Price
		obj["CourierPrice"] = prod.PriceKurir
		obj["ProvinceID"] = mitra.ProvinceID

		var midtransError *midtrans.Error
		token, midtransError := payment.MidtransCreatePayment(resi, prod.Price, form.Name, form.Phone)
		if midtransError != nil {
			log.Println("Payment failed")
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

	c.JSON(200, gin.H{
		"message": "Order added successfully",
		"data":    tokenPayment,
	})
}
