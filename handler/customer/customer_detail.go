package customer

import (
	"net/http"
	"strconv"

	log "xpdisi.id/api/log"

	"github.com/gin-gonic/gin"
	"xpdisi.id/api/database"
)

func (u *Customer) ViewCustomer(c *gin.Context) {

	// Get the customer
	customerID, _ := strconv.Atoi(c.Params.ByName("customerId"))
	var data database.Customer
	err := u.db.
		Preload("Province").
		Preload("Regency").
		Preload("District").
		Preload("Village").
		Where("id = ?", customerID).
		Find(&data).Error

	if err != nil {
		log.Error(err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "data": data})

}
