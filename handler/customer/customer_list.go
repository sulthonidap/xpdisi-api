package customer

import (
	"net/http"
	"strconv"

	jwt "github.com/appleboy/gin-jwt/v2"
	"github.com/gin-gonic/gin"
	"xpdisi.id/api/database"
)

func (u *Customer) ListCustomer(c *gin.Context) {
	// Check user role for authorization
	claims := jwt.ExtractClaims(c)
	role := claims["role"].(string)

	// Allow access for admin, cco, and operasional roles
	if role != "admin" && role != "cco" && role != "operasional" && role != "lab-mitra" {
		c.JSON(http.StatusForbidden, gin.H{"error": "You're not allowed to access this resource"})
		return
	}

	// Get customer data with pagination
	search := c.Query("search")
	lastId, _ := strconv.Atoi(c.Query("lastId"))
	page, _ := strconv.Atoi(c.Query("page"))
	perPage, _ := strconv.Atoi(c.Query("perPage"))
	isLab := c.Query("isLab")

	if page == 0 {
		page = 1
	}

	if perPage == 0 {
		perPage = 10
	}

	if perPage > 1000 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "perPage limit exceeded"})
		return
	}

	list := []database.Customer{}

	sql := u.db.
		Table("customers").
		Select("*")

	if search != "" {
		sql = sql.Where("fullname LIKE ? OR phone LIKE ? OR ref_no LIKE ?", "%"+search+"%", "%"+search+"%", "%"+search+"%")
	}

	if isLab == "true" {
		sql = sql.Where("is_lab = ?", true)
	}

	var total int64
	sql2 := sql
	if err := sql2.Count(&total).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	err := sql.
		Where("id > ?", lastId).
		Order("id ASC").
		Limit(perPage).
		Scan(&list).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":  list,
		"total": total,
	})
}

func (u *Customer) FindCustomer(c *gin.Context) {
	refNo := c.Param("search")
	var customer database.Customer

	err := u.db.
		Table("customers").
		Where("ref_no = ?", refNo).
		First(&customer).Error

	if err != nil {
		if err.Error() == "record not found" {
			c.JSON(http.StatusNotFound, gin.H{
				"message": "No customer found with this reference number",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": customer,
	})
}
