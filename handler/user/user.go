package user

import (
	"net/http"
	"strconv"
	"time"

	log "xpdisi.id/api/log"

	jwt "github.com/appleboy/gin-jwt/v2"
	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"xpdisi.id/api/database"
)

type User struct {
	db *gorm.DB
}

func NewUser(db *gorm.DB) *User {
	return &User{
		db: db,
	}
}

// ListUser list all user
func (u *User) ListUser(c *gin.Context) {
	var users []database.User
	role := c.Query("role")
	status := c.Query("status")
	active := c.Query("active")
	mitra := c.Query("mitra")

	dateStart := c.Query("date-start")
	dateEnd := c.Query("date-end")

	claims := jwt.ExtractClaims(c)
	mitraID := int(claims["mitraID"].(float64))

	// Get data list user
	sql := u.db.Debug()

	if role != "" {
		sql = sql.Where("role = ?", role)
	}

	if role == "kurir" {
		if mitraID != 0 {
			sql = sql.Where("mitra_id= ?", mitraID)
		}
	} else {
		if mitraID != 0 {
			sql = sql.Where("mitra_id= ?", mitraID)
		}
	}

	if status != "all" {
		if status == "coordinator" {
			sql = sql.Where("coordinator = ?", true)
		}
		if status == "regular" {
			sql = sql.Where("coordinator = ?", false)
		}
	}

	if mitra != "" {
		sql = sql.Where("mitra_id = ?", mitra)
	}

	if active == "active" {
		sql = sql.Where("active = TRUE")
	} else if active == "inactive" {
		sql = sql.Where("active = FALSE")
	}

	if dateStart != "" && dateEnd != "" {
		// Validate date range (30 days)
		timeDateStart, _ := time.Parse("2006-01-02 15:04:05", dateStart)
		timeDateEnd, _ := time.Parse("2006-01-02 15:04:05", dateEnd)
		days := int(timeDateEnd.Sub(timeDateStart).Hours() / 24)
		if days > 30 {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Date range is limited to 30 days",
			})
			return
		}
		sql.Where("created_at BETWEEN ? AND ?", dateStart, dateEnd)
	}

	sql.Preload("Mitra").Order("id desc").Find(&users)
	c.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "data": users})
}

// User form
type userForm struct {
	ID           string `form:"id" json:"id"`
	Username     string `form:"username" json:"username"`
	Fullname     string `form:"fullname" json:"fullname" binding:"required"`
	Phone        string `form:"phone" json:"phone"`
	Password     string `form:"password" json:"password"`
	Role         string `form:"role" json:"role" binding:"required"`
	ForceCpw     string `form:"forceCpw" json:"forceCpw"`
	Mitra        *int   `json:"mitra,omitempty"`
	MitraFarmasi *int   `json:"mitraFarmasi,omitempty"`
	Integrator   *int   `json:"integrator,omitempty"`
}

// AddUser add a user
func (u *User) AddUser(c *gin.Context) {
	var form userForm
	if err := c.ShouldBind(&form); err != nil {
		log.Error(err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Only admin are allowed
	claims := jwt.ExtractClaims(c)
	if claims["role"] == "admin" || claims["role"] == "mitra" || claims["role"] == "operasional" || claims["role"] == "operasional-mitra" {

		// Check operation
		var err error
		var ops string
		if form.ID != "" && form.ID != "0" {
			// Edit mode
			ops = "Update a user data: " + form.ID
			var user database.User
			u.db.Where("id = ?", form.ID).Find(&user)
			updateData := make(map[string]interface{})

			if form.Username != "" {
				updateData["Username"] = form.Username
			}
			if form.Fullname != "" {
				updateData["Fullname"] = form.Fullname
			}
			if form.Phone != "" {
				updateData["Phone"] = form.Phone
			}
			if form.Mitra != nil {
				updateData["MitraID"] = form.Mitra
			}
			if form.MitraFarmasi != nil {
				updateData["MitraFarmasiID"] = form.MitraFarmasi
			}
			if form.Integrator != nil {
				updateData["IntegratorID"] = form.Integrator
			}
			if form.ForceCpw == "active" {
				updateData["ForceCpw"] = true
			}
			if form.ForceCpw == "inactive" {
				updateData["ForceCpw"] = false
			}
			err = u.db.Model(&user).Updates(&updateData).Error

		} else {
			// Insert mode
			ops = "Add a new user"
			// Validate username
			if u.isUserExist(form.Username) {
				log.Error("Username already exist")
				c.JSON(http.StatusBadRequest, gin.H{
					"status":  http.StatusBadRequest,
					"message": "Username already exist"})
				return
			}

			pass, _ := bcrypt.GenerateFromPassword([]byte(form.Password), 14)
			err = u.db.Create(&database.User{
				Username:       form.Username,
				Fullname:       form.Fullname,
				Phone:          form.Phone,
				Password:       string(pass),
				Role:           form.Role,
				MitraID:        form.Mitra,
				MitraFarmasiID: form.MitraFarmasi,
				IntegratorID:   form.Integrator,
				ForceCpw:       form.ForceCpw == "active" && true,
			}).Error
		}

		if err != nil {
			log.Error(err)
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		// Activity log
		database.AddActivity(
			claims["username"].(string),
			ops,
			c,
		)

		c.JSON(http.StatusOK, gin.H{
			"status":  http.StatusOK,
			"message": "Add user success"})
	} else {
		log.Error("Operation not allowed")
		c.JSON(http.StatusForbidden, gin.H{"error": "Operation not allowed"})
		return
	}
}

func (u *User) isUserExist(username string) bool {
	var count int64

	// Check duplicate username
	u.db.Model(&database.User{}).Where(
		"username = ?", username).Count(&count)

	return count > 0
}

func (u *User) ViewUser(c *gin.Context) {

	// Get single data user
	userID, _ := strconv.Atoi(c.Params.ByName("userId"))
	var data database.User
	u.db.
		Preload("Mitra").
		Where("id = ?", userID).
		Find(&data)
	c.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "data": data})
}

type addMitraBody struct {
	MitraID int `form:"mitraId"`
	UserID  int `form:"userId"`
}

func (u *User) SelectCourierMitra(c *gin.Context) {
	var form addMitraBody

	if err := c.ShouldBind(&form); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Add multi mitra on user courier
	mitra := MitraCheck(form.MitraID, form.UserID)
	if !mitra {
		courierMitra := database.CourierMitra{
			UserID:  &form.UserID,
			MitraID: &form.MitraID,
		}

		err := database.DBConn.Create(&courierMitra).Error
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Mitra successfully added",
	})
}

func MitraCheck(mitra_id int, user_id int) bool {
	var count int64

	// Check duplicate mitra on user courier
	database.DBConn.
		Table("courier_mitras cm").
		Where("cm.mitra_id = ?", mitra_id).
		Where("cm.user_id = ?", user_id).
		Count(&count)

	return count > 0
}

func (u *User) DeleteMitraByCourier(c *gin.Context) {
	// Get parameters from request
	userID, err := strconv.Atoi(c.Param("userId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid userId parameter"})
		return
	}

	mitraID, err := strconv.Atoi(c.Param("mitraId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid mitraId parameter"})
		return
	}

	// Validate parameters
	if userID <= 0 || mitraID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid userId or mitraId"})
		return
	}

	// Connect to the database
	db := database.DBConn

	// Find the record in the courier_mitras table
	var courierMitra database.CourierMitra
	result := db.Unscoped().Where("user_id = ? AND mitra_id = ?", userID, mitraID).Delete(&courierMitra)

	// Check if the record exists
	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Record not found"})
		return
	}

	// Delete the record
	// db.Delete(&courierMitra)

	c.JSON(http.StatusOK, gin.H{"message": "Record deleted successfully"})
}

func (m *User) ListMitraByCourier(c *gin.Context) {
	var mitra []database.CourierMitra
	sql := database.DBConn
	q := c.Request.URL.Query()

	if user, ok := q["user"]; ok {
		sql = sql.Where("user_id = ?", user[0])
	}
	err := sql.Preload("Mitra").Find(&mitra).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "data": mitra})
}

// List courier user owned by mitra taken from it JWT claim
func (u *User) ListCourier(c *gin.Context) {
	var courier []database.CourierMitra

	claims := jwt.ExtractClaims(c)
	mitraID := int(claims["mitraID"].(float64))

	sql := u.db.Debug()

	if mitraID != 0 {
		sql = sql.Where("mitra_id= ?", mitraID)
	}

	sql.Preload("User").Order("user_id desc").Find(&courier)
	c.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "data": courier})
}

// List Courier user, identified by mitra id in URL param
func (u *User) ListCourierMitra(c *gin.Context) {
	mitraID := c.Query("mitra")
	var couriers []database.User

	if err := u.db.Joins("LEFT JOIN courier_mitras ON courier_mitras.user_id = users.id").
		Where("courier_mitras.mitra_id = ?", mitraID).
		Find(&couriers).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": http.StatusInternalServerError, "error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "data": couriers})
}
