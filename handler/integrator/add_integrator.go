package integrator

import (
	"net/http"

	log "xpdisi.id/api/log"

	jwt "github.com/appleboy/gin-jwt/v2"
	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"xpdisi.id/api/database"
)

// Integrator form
type integratorForm struct {
	ID       string `form:"id" json:"id"`
	Name     string `form:"name" json:"name" binding:"required"`
	Username string `form:"username" json:"username" binding:"required"`
	Password string `form:"password"`
	Webhook  string `form:"webhook" json:"webhook" binding:"required"`
}

// AddIntegrator add a user
func (u *Integrator) AddIntegrator(c *gin.Context) {
	var form integratorForm
	if err := c.ShouldBind(&form); err != nil {
		log.Error(err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Only admin are allowed
	claims := jwt.ExtractClaims(c)
	if claims["role"] != "admin" {
		log.Error("Bad request")
		c.JSON(http.StatusOK, gin.H{"status": http.StatusForbidden,
			"message": "Bad request"})
		return
	}

	// Check operation
	var err error
	var ops string
	if form.ID != "" && form.ID != "0" {
		// Edit mode
		ops = "Update a integrator data: " + form.ID
		var integrator database.Integrator
		u.db.Where("id = ?", form.ID).Find(&integrator)

		data := make(map[string]interface{})
		if form.Name != "" {
			data["Name"] = form.Name
		}
		if form.Username != "" {
			data["Username"] = form.Username
		}
		if form.Webhook != "" {
			data["Webhook"] = form.Webhook
		}

		err = u.db.Model(&integrator).Updates(&data).Error
	} else {
		// Insert mode
		ops = "Add a new integrator"

		pass, errGenerate := bcrypt.GenerateFromPassword([]byte(form.Password), 14)
		if errGenerate != nil {
			log.Error(errGenerate)
			c.JSON(http.StatusBadRequest, gin.H{"error": errGenerate.Error()})
			return
		}

		err = u.db.Create(&database.Integrator{
			Name:     form.Name,
			Username: form.Username,
			Webhook:  form.Webhook,
			Password: string(pass),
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
		"message": ops})

}

func (u *Integrator) AddIntegratorDashboard(c *gin.Context) {
	var form integratorForm
	if err := c.ShouldBind(&form); err != nil {
		log.Error(err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Only admin are allowed
	// claims := jwt.ExtractClaims(c)
	// if claims["role"] != "admin" {
	// 	log.Error("Bad request")
	// 	c.JSON(http.StatusOK, gin.H{"status": http.StatusForbidden,
	// 		"message": "Bad request"})
	// 	return
	// }

	// Check operation
	var err error
	var ops string
	if form.ID != "" && form.ID != "0" {
		// Edit mode
		ops = "Update a integrator data: " + form.ID
		var integrator database.Integrator
		u.db.Where("id = ?", form.ID).Find(&integrator)

		data := make(map[string]interface{})
		if form.Name != "" {
			data["Name"] = form.Name
		}
		if form.Username != "" {
			data["Username"] = form.Username
		}
		if form.Webhook != "" {
			data["Webhook"] = form.Webhook
		}

		err = u.db.Model(&integrator).Updates(&data).Error
	} else {
		// Insert mode
		ops = "Add a new integrator"

		pass, errGenerate := bcrypt.GenerateFromPassword([]byte(form.Password), 14)
		if errGenerate != nil {
			log.Error(errGenerate)
			c.JSON(http.StatusBadRequest, gin.H{"error": errGenerate.Error()})
			return
		}

		err = u.db.Create(&database.Integrator{
			Name:     form.Name,
			Username: form.Username,
			Webhook:  form.Webhook,
			Password: string(pass),
		}).Error
	}

	if err != nil {
		log.Error(err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Activity log
	// database.AddActivity(
	// 	claims["username"].(string),
	// 	ops,
	// 	c,
	// )

	c.JSON(http.StatusOK, gin.H{
		"status":  http.StatusOK,
		"message": ops})

}
