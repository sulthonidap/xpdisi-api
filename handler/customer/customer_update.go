package customer

import (
	"fmt"
	"net/http"

	log "xpdisi.id/api/log"

	"github.com/gin-gonic/gin"
	"xpdisi.id/api/database"
)

type customerEditForm struct {
	RefNo             string `json:"refNo" form:"refNo"`
	Fullname          string `json:"fullname" form:"fullname"`
	Address           string `json:"address" form:"address"`
	Benchmark         string `json:"benchmark" form:"benchmark"`
	Phone             string `json:"phone" form:"phone"`
	ProvinceID        int    `json:"provinceID" form:"provinceID"`
	RegencyID         int    `json:"regencyID" form:"regencyID"`
	DistrictID        int    `json:"districtID" form:"districtID"`
	VillageID         int    `json:"villageID" form:"villageID"`
	LocationAddress   string `json:"locationAddress" form:"locationAddress"`
	LocationLatitude  string `json:"locationLatitude" form:"locationLatitude"`
	LocationLongitude string `json:"locationLongitude" form:"locationLongitude"`
}

func (u *Customer) EditCustomer(c *gin.Context) {
	// Prepare form
	var form customerEditForm
	if err := c.ShouldBind(&form); err != nil {
		log.Error(err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get customer
	id := c.Param("customerId")
	var customer database.Customer
	database.DBConn.
		Where("id = ?", id).
		First(&customer)

	if customer.ID == 0 {
		log.Error("Customer not found")
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Errorf("order not found")})
		return
	}

	// Update customer
	err := database.DBConn.Model(&customer).Updates(database.Customer{
		RefNo:      form.RefNo,
		Fullname:   form.Fullname,
		Address:    form.Address,
		Benchmark:  form.Benchmark,
		Phone:      form.Phone,
		ProvinceID: &form.ProvinceID,
		RegencyID:  &form.RegencyID,
		DistrictID: &form.DistrictID,
		VillageID:  &form.VillageID,
	}).Error

	if err != nil {
		log.Error(err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "data": customer})
}

func (u *Customer) UpdateCustomerGoogleBenchmark(c *gin.Context) {
	// Prepare form
	var form customerEditForm
	if err := c.ShouldBind(&form); err != nil {
		log.Error(err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get customer
	id := c.Param("customerId")
	var customer database.Customer
	database.DBConn.
		Where("id = ?", id).
		First(&customer)

	if customer.ID == 0 {
		log.Error("Customer not found")
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Errorf("order not found")})
		return
	}

	// Update google benchmark
	err := database.DBConn.Model(&customer).Updates(database.Customer{
		LocationAddress:   form.LocationAddress,
		LocationLatitude:  form.LocationLatitude,
		LocationLongitude: form.LocationLongitude,
	}).Error

	if err != nil {
		log.Error(err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "data": customer})
}
