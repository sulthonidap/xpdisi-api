package customer

import (
	"errors"
	"net/http"
	"strconv"

	log "xpdisi.id/api/log"

	jwt "github.com/appleboy/gin-jwt/v2"
	"github.com/gin-gonic/gin"
	"xpdisi.id/api/database"
)

type customerAddressForm struct {
	ID                *int   `form:"id" json:"id"`
	Address           string `form:"address" json:"address"`
	ProvinceID        int    `form:"provinceID" json:"provinceID"`
	RegencyID         int    `form:"regencyID" json:"regencyID"`
	DistrictID        int    `form:"districtID" json:"districtID"`
	VillageID         int    `form:"villageID" json:"villageID"`
	Benchmark         string `form:"benchmark" json:"benchmark"`
	LocationAddress   string `form:"locationAddress" json:"locationAddress"`
	LocationLatitude  string `form:"locationLatitude" json:"locationLatitude"`
	LocationLongitude string `form:"locationLongitude" json:"locationLongitude"`
	Category          string `form:"category" json:"category"`
	Default           string `form:"default" json:"default"`
	Customer          int    `form:"customer" json:"customer"`
}

func AddCustomerAddress(c *gin.Context) {
	// Bind form
	var form customerAddressForm
	if err := c.ShouldBind(&form); err != nil {

		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	// Process request
	var err error
	var ops string
	if form.ID != nil {
		// Edit mode
		ops = "Update customer address data: " + strconv.Itoa(*form.ID)

		var CustomerAddress database.CustomerAddress
		database.DBConn.Where("id = ?", form.ID).Find(&CustomerAddress)

		updateData := make(map[string]interface{})
		if form.Address != "" {
			updateData["Address"] = form.Address
		}
		if form.ProvinceID != 0 {
			updateData["ProvinceID"] = form.ProvinceID
		}
		if form.RegencyID != 0 {
			updateData["RegencyID"] = form.RegencyID
		}
		if form.DistrictID != 0 {
			updateData["DistrictID"] = form.DistrictID
		}
		if form.VillageID != 0 {
			updateData["VillageID"] = form.VillageID
		}
		if form.Benchmark != "" {
			updateData["Benchmark"] = form.Benchmark
		}
		if form.LocationAddress != "" {
			updateData["LocationAddress"] = form.LocationAddress
		}
		if form.LocationLatitude != "" {
			updateData["LocationLatitude"] = form.LocationLatitude
		}
		if form.LocationLongitude != "" {
			updateData["LocationLongitude"] = form.LocationLongitude
		}
		if form.Category != "" {
			updateData["Category"] = form.Category
		}
		if form.Default == "inactive" {
			updateData["Default"] = false
		}
		if form.Default == "active" {
			updateData["Default"] = true
		}

		err = database.DBConn.Model(&CustomerAddress).Updates(&updateData).Error

	} else {
		// Insert mode
		ops = "Add new customer address"
		newCustomerAddress := database.CustomerAddress{
			Address:           form.Address,
			ProvinceID:        &form.ProvinceID,
			RegencyID:         &form.RegencyID,
			DistrictID:        &form.DistrictID,
			VillageID:         &form.VillageID,
			Benchmark:         form.Benchmark,
			LocationAddress:   form.LocationAddress,
			LocationLatitude:  form.LocationLatitude,
			LocationLongitude: form.LocationLongitude,
			Category:          form.Category,
			CustomerID:        int(form.Customer),
		}
		err = database.DBConn.Create(&newCustomerAddress).Error
		if err != nil {
			log.Error(err)
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		if newCustomerAddress.ID == 0 {
			err = errors.New("customer address ID not found")
			log.Error(err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		if form.Default == "active" {
			var addressDefault database.Customer
			database.DBConn.Where("id = ?", form.Customer).Find(&addressDefault)

			obj := make(map[string]interface{})
			if form.Default == "active" {
				obj["DefaultAddress"] = newCustomerAddress.ID
			}
			err = database.DBConn.Model(&addressDefault).Updates(&obj).Error
			if err != nil {
				log.Error(err)
				c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
				return
			}

		}
	}

	if err != nil {
		log.Error(err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	log.Info(ops)

	c.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "message": "Success adding customer address"})
}

func (u *Customer) ListCustomerAddress(c *gin.Context) {

	// Get the customer's addresses
	claims := jwt.ExtractClaims(c)
	cid := claims["id"]
	var data []database.CustomerAddress
	err := u.db.
		Preload("Province").
		Preload("Regency").
		Preload("District").
		Preload("Village").
		Preload("Customer").
		Where("customer_id = ?", cid).
		Find(&data).Error

	if err != nil {
		log.Error(err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "data": data})

}

func (u *Customer) ViewCustomerAddress(c *gin.Context) {

	// Get single customer address
	id := c.Param("id")
	var data database.CustomerAddress
	err := u.db.
		Preload("Province").
		Preload("Regency").
		Preload("District").
		Preload("Village").
		Where("id = ?", id).
		Find(&data).Error

	if err != nil {
		log.Error(err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "data": data})

}

func DeleteCustomerAddress(c *gin.Context) {
	id := c.Param("id")

	database.DBConn.Exec("DELETE FROM customer_addresses WHERE id = ?", id)

	err := database.DBConn.Unscoped().Delete(database.CustomerAddress{}, "id = ?", id).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Address deleted successfully",
	})
}

func DefaultCustomerAddress(c *gin.Context) {

	// Setting one of customer's address to default
	claims := jwt.ExtractClaims(c)
	cid := claims["id"]

	id := c.Param("id")

	idAddress, err := strconv.Atoi(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID format"})
		return
	}

	err = database.DBConn.Model(&database.Customer{}).
		Where("id = ?", cid).
		Updates(database.Customer{
			DefaultAddress: &idAddress}).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Setting address default successfully",
	})
}
