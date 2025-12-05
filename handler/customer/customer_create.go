package customer

import (
	"fmt"
	"net/http"

	log "xpdisi.id/api/log"

	jwt "github.com/appleboy/gin-jwt/v2"
	"github.com/gin-gonic/gin"
	"xpdisi.id/api/database"
)

type createCustomerForm struct {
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
	Password          string `json:"password" form:"password"`
	IsLab             bool   `json:"isLab" form:"isLab"`
}

func CreateCustomer(c *gin.Context) {

	// Add new customer
	var form createCustomerForm
	if err := c.ShouldBind(&form); err != nil {
		log.Error(err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Admin & CCO are allowed
	claims := jwt.ExtractClaims(c)
	if claims["role"] == "cco" || claims["role"] == "admin" || claims["role"] == "lab-mitra" {

		// Check operation
		var err error
		var ops string
		{
			// Insert mode
			ops = "Add a new user"
			// Validate phone's customer
			if isUserExist(form.Phone) {
				log.Info("Customer already exist")
				c.JSON(http.StatusBadRequest, gin.H{
					"status":  http.StatusBadRequest,
					"message": "Customer already exist"})
				return
			}

			err = database.DBConn.Create(&database.Customer{
				RefNo:             form.RefNo,
				Fullname:          form.Fullname,
				Phone:             form.Phone,
				Address:           form.Address,
				ProvinceID:        &form.ProvinceID,
				RegencyID:         &form.RegencyID,
				DistrictID:        &form.DistrictID,
				VillageID:         &form.VillageID,
				Benchmark:         form.Benchmark,
				LocationAddress:   form.LocationAddress,
				LocationLatitude:  form.LocationLatitude,
				LocationLongitude: form.LocationLongitude,
				Password:          "",
				IsLab:             form.IsLab,
			}).Error
		}

		if err != nil {
			log.Error(err)
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		// Activity log
		database.AddActivity(
			claims["fullname"].(string),
			ops,
			c,
		)

		c.JSON(http.StatusOK, gin.H{
			"status":  http.StatusOK,
			"message": "Add customer success"})
	} else {
		log.Error("Operation not allowed")
		c.JSON(http.StatusForbidden, gin.H{"error": "Operation not allowed"})
		return
	}
}

func isUserExist(phone string) bool {
	var count int64
	database.DBConn.Model(&database.Customer{}).
		Where("phone = ?", phone).
		Count(&count)

	return count > 0
}

type updateLabStatusForm struct {
	IsLab bool `json:"isLab" form:"isLab"`
}

func UpdateCustomerLabStatus(c *gin.Context) {
	// Get customer ID from URL parameter
	customerID := c.Param("customerId")
	if customerID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Customer ID is required"})
		return
	}

	// Bind form
	var form updateLabStatusForm
	if err := c.ShouldBind(&form); err != nil {
		log.Error(err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Admin & CCO are allowed
	claims := jwt.ExtractClaims(c)
	if claims["role"] == "cco" || claims["role"] == "admin" || claims["role"] == "lab-mitra" || claims["role"] == "operasional" {
		// Check if customer exists
		var customer database.Customer
		if err := database.DBConn.First(&customer, customerID).Error; err != nil {
			log.Error(err)
			c.JSON(http.StatusNotFound, gin.H{
				"status":  http.StatusNotFound,
				"message": "Customer not found"})
			return
		}

		// Update lab status
		err := database.DBConn.Model(&customer).Update("is_lab", form.IsLab).Error
		if err != nil {
			log.Error(err)
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		// Activity log
		ops := fmt.Sprintf("Update customer lab status to %t", form.IsLab)
		database.AddActivity(
			claims["fullname"].(string),
			ops,
			c,
		)

		c.JSON(http.StatusOK, gin.H{
			"status":  http.StatusOK,
			"message": "Customer lab status updated successfully"})
	} else {
		log.Error("Operation not allowed")
		c.JSON(http.StatusForbidden, gin.H{"error": "Operation not allowed"})
		return
	}
}
