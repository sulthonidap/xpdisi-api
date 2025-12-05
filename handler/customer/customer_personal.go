package customer

import (
	"fmt"
	"net/http"

	log "xpdisi.id/api/log"

	jwt "github.com/appleboy/gin-jwt/v2"
	"github.com/gin-gonic/gin"
	"xpdisi.id/api/database"
)

type customerPersonalForm struct {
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

func (u *Customer) CustomerPersonal(c *gin.Context) {
	// Prepare form
	var form customerPersonalForm
	if err := c.ShouldBind(&form); err != nil {
		log.Error(err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get the customer
	claims := jwt.ExtractClaims(c)
	uid := claims["id"]
	var customer database.Customer
	database.DBConn.
		Where("id = ?", uid).
		First(&customer)

	if customer.ID == 0 {
		log.Error("Customer not found")
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Errorf("customer not found")})
		return
	}

	// Update customer's personal data
	err := u.db.Model(&customer).Updates(database.Customer{
		RefNo:             form.RefNo,
		Fullname:          form.Fullname,
		Address:           form.Address,
		Benchmark:         form.Benchmark,
		Phone:             form.Phone,
		ProvinceID:        &form.ProvinceID,
		RegencyID:         &form.RegencyID,
		DistrictID:        &form.DistrictID,
		VillageID:         &form.VillageID,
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
