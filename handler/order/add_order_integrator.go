package order

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	log "xpdisi.id/api/log"

	"github.com/gin-gonic/gin"
	"xpdisi.id/api/database"
)

type orderForm struct {
	ID           int    `form:"id" json:"id"`
	Slug         string `form:"slug" json:"slug" binding:"required"`
	Name         string `json:"name" form:"name" binding:"required"`
	Phone        string `json:"phone" form:"phone" binding:"required"`
	RefNo        string `json:"refNo" form:"refNo"`
	Queue        string `json:"queue" form:"queue" binding:"required"`
	Address      string `json:"address" form:"address" binding:"required"`
	Benchmark    string `json:"benchmark" form:"benchmark"`
	Latitude     string `json:"latitude" form:"latitude"`
	Longitude    string `json:"longitude" form:"longitude"`
	ProductID    int    `json:"productID" form:"productID" binding:"required"`
	VillageID    int    `json:"villageID" form:"villageID"`
	DistrictID   int    `json:"districtID" form:"districtID"`
	RegencyID    int    `json:"regencyID" form:"regencyID"`
	ProvinceID   int    `json:"provinceID" form:"provinceID"`
	ProvinceName string `json:"provinceName" form:"provinceName"`
	RegencyName  string `json:"regencyName" form:"regencyName"`
	DistrictName string `json:"districtName" form:"districtName"`
	VillageName  string `json:"villageName" form:"villageName"`
}

func (u *Order) AddOrderIntegrator(c *gin.Context) {
	var form orderForm

	if err := c.ShouldBind(&form); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	mitraSlug := form.Slug

	var mitra database.Mitra
	u.db.Where("slug = ?", mitraSlug).First(&mitra)

	mitraIdStr := fmt.Sprintf("%v", mitra.ID)
	mitraIdInt := int(mitra.ID)

	defer func() {
		// If status is preprocess and paid is true, then this is a new order
		// Send notification in async via redi
		log.Info("Mitra: IsNotificationEnabled: " + strconv.FormatBool(mitra.IsNotificationEnabled))
		if mitra.IsNotificationEnabled && c.Query("status") == "preprocess" && c.Query("paid") == "true" {
			log.Info("Sending new-order notification to redis")
			go func() {
				err := u.redis.Publish(c, "xpdisi", "{\"id\":\""+mitraIdStr+"\", \"event\":\"new-order\"}")
				if err != nil {
					log.Error(err)
				}
			}()
		}
	}()

	// Get data regencies
	var regency database.Regency
	err := u.db.Where("id = ?", &mitra.RegencyID).Find(&regency).Error
	if err != nil {
		log.Error(err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Get data product
	var prod database.MitraProduct
	err = u.db.Where("id = ?", form.ProductID).Find(&prod).Error
	if err != nil {
		log.Error(err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	orderData := database.Order{
		Name:              form.Name,
		Phone:             form.Phone,
		RefNo:             form.RefNo,
		Queue:             form.Queue,
		Address:           form.Address,
		Benchmark:         form.Benchmark,
		LocationLatitude:  form.Latitude,
		LocationLongitude: form.Longitude,
		MitraID:           &mitraIdInt,
		MitraProductID:    &form.ProductID,
		ProvinceName:      form.ProvinceName,
		RegencyName:       form.RegencyName,
		DistrictName:      form.DistrictName,
		VillageName:       form.VillageName,
	}
	if form.ProvinceID != 0 {
		orderData.ProvinceID = &form.ProvinceID
	}
	if form.RegencyID != 0 {
		orderData.RegencyID = &form.RegencyID
	}
	if form.DistrictID != 0 {
		orderData.DistrictID = &form.DistrictID
	}
	if form.VillageID != 0 {
		orderData.VillageID = &form.VillageID
	}

	// Create order by integrator
	if err = u.db.Table("orders").Create(&orderData).Error; err != nil {
		log.Error(err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	} else {
		var number = fmt.Sprintf("%010d", orderData.ID)
		currentDate := time.Now().Format("060102")
		var resi = currentDate + number
		obj := make(map[string]interface{})
		obj["Resi"] = resi
		obj["ProductPrice"] = prod.Price
		obj["CourierPrice"] = prod.PriceKurir
		obj["PreprocessDate"] = time.Now()

		orderData.Resi = resi

		err = u.db.Model(&database.Order{}).Where("id = ?", orderData.ID).Updates(&obj).Error
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
	}

	responseData := make(map[string]interface{})
	responseData["id"] = orderData.ID
	responseData["resi"] = orderData.Resi
	responseData["name"] = orderData.Name
	responseData["phone"] = orderData.Phone
	responseData["queue"] = orderData.Queue
	responseData["address"] = orderData.Address
	responseData["provinceName"] = orderData.ProvinceName
	responseData["regencyName"] = orderData.RegencyName
	responseData["districtName"] = orderData.DistrictName
	responseData["villageName"] = orderData.VillageName
	responseData["mitraName"] = mitra.Name
	responseData["productPrice"] = prod.Price
	responseData["preprocessDate"] = time.Now()

	c.JSON(200, gin.H{
		"message": "Order added successfully",
		"data":    responseData,
	})
}
