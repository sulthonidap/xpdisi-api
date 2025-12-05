package middleware

import (
	"errors"
	"net/http"
	"os"
	"time"

	log "xpdisi.id/api/log"

	jwt "github.com/appleboy/gin-jwt/v2"
	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gopkg.in/ezzarghili/recaptcha-go.v4"
	"gorm.io/gorm"
	"xpdisi.id/api/config"
	"xpdisi.id/api/database"
)

type loginBody struct {
	Username        string `form:"username" binding:"required"`
	Password        string `form:"password" binding:"required"`
	CaptchaResponse string `form:"captchaResponse"`
}

type User struct {
	ID             uint   `json:"id"`
	Fullname       string `json:"fullname"`
	Phone          string `json:"phone"`
	Username       string `json:"username"`
	Password       string `json:"-"`
	Role           string `json:"role"`
	Coordinator    bool   `json:"coordinator"`
	MitraID        uint   `json:"mitraID"`
	MitraFarmasiID uint   `json:"mitraFarmasiID"`
	IntegratorID   uint   `json:"integratorID"`

	ForceCpw bool `json:"forceCpw"`
}

type AuthOptions struct {
	Roles []string
}

func Auth(options *AuthOptions, db *gorm.DB) *jwt.GinJWTMiddleware {
	cfg := config.GetAll()

	if database.DBConn == nil {
		database.DBConn = db
	}

	var userId uint

	authMiddleware, err := jwt.New(&jwt.GinJWTMiddleware{
		Realm:       "xpdisi-api",
		Key:         []byte(cfg.Jwt.Secret),
		Timeout:     time.Hour * 24,
		MaxRefresh:  time.Hour * 24,
		IdentityKey: "id",
		PayloadFunc: func(data interface{}) jwt.MapClaims {
			if v, ok := data.(*User); ok {
				return jwt.MapClaims{
					"ID":             v.ID,
					"id":             v.ID,
					"fullname":       v.Fullname,
					"username":       v.Username,
					"phone":          v.Phone,
					"role":           v.Role,
					"forceCpw":       v.ForceCpw,
					"coordinator":    v.Coordinator,
					"mitraID":        v.MitraID,
					"mitraFarmasiID": v.MitraFarmasiID,
					"integratorID":   v.IntegratorID,
				}
			}
			return jwt.MapClaims{}
		},
		IdentityHandler: func(c *gin.Context) interface{} {
			claims := jwt.ExtractClaims(c)
			id, _ := claims["id"].(float64)
			mitraID, _ := claims["mitraID"].(float64)
			mitraFarmasiID, _ := claims["mitraFarmasiID"].(float64)
			integratorID, _ := claims["integratorID"].(float64)

			return &User{
				ID:             uint(id),
				Fullname:       claims["fullname"].(string),
				Phone:          claims["phone"].(string),
				Username:       claims["username"].(string),
				Role:           claims["role"].(string),
				Coordinator:    claims["coordinator"].(bool),
				ForceCpw:       claims["forceCpw"].(bool),
				MitraID:        uint(mitraID),
				MitraFarmasiID: uint(mitraFarmasiID),
				IntegratorID:   uint(integratorID),
			}
		},
		Authenticator: func(c *gin.Context) (interface{}, error) {
			var user User
			var values loginBody

			if err := c.ShouldBind(&values); err != nil {
				return "", jwt.ErrMissingLoginValues
			}

			recaptchaSecret := os.Getenv("RECAPTCHA_SECRET")
			if recaptchaSecret != "" {
				captcha, _ := recaptcha.NewReCAPTCHA(recaptchaSecret, recaptcha.V3, 10*time.Second)
				if err := captcha.Verify(values.CaptchaResponse); err != nil {
					return nil, errors.New("ReCaptcha sudah kadaluarsa, reload halaman ini terlebih dulu")
				}
			}

			result := database.DBConn.Where("username = ? AND active = TRUE", values.Username).First(&user)
			if result.Error != nil {
				return nil, errors.New("username atau password salah")
				// return nil, jwt.ErrFailedAuthentication
			}

			userId = user.ID

			err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(values.Password))
			if err != nil {
				return nil, errors.New("username atau password salah")
			}

			var userData database.User
			database.DBConn.Where("id = ?", userId).Find(&userData)

			return &user, nil
		},
		Authorizator: func(data interface{}, c *gin.Context) bool {
			user, ok := data.(*User)
			if !ok {
				return false
			}

			if len(options.Roles) > 0 {
				for _, role := range options.Roles {
					if role == user.Role {
						return true
					}
				}

				return false
			}

			return true
		},
		Unauthorized: func(c *gin.Context, code int, message string) {
			c.JSON(code, gin.H{
				"code":    code,
				"message": message,
			})
		},
		LoginResponse: func(c *gin.Context, code int, token string, t time.Time) {
			var user database.User
			database.DBConn.Preload("Mitra").First(&user, userId)

			c.JSON(http.StatusOK, gin.H{
				"code":           code,
				"message":        "login successfully",
				"token":          token,
				"expire":         t.Format(time.RFC3339),
				"ID":             user.ID,
				"id":             user.ID,
				"mitraID":        user.MitraID,
				"mitraFarmasiID": user.MitraFarmasiID,
				"integratorID":   user.IntegratorID,
				"username":       user.Username,
				"fullname":       user.Fullname,
				"phone":          user.Phone,
				"role":           user.Role,
				"active":         user.Active,
				"coordinator":    user.Coordinator,
			})
		},
		TokenLookup:   "header: Authorization, query: token, cookie: jwt",
		TokenHeadName: "Bearer",
		TimeFunc:      time.Now,
	})

	if err != nil {
		log.Error("JWT Error:" + err.Error())
	}

	return authMiddleware
}

type loginCustomerBody struct {
	Phone    string `form:"phone" binding:"required"`
	Password string `form:"password" binding:"required"`
}

type Customer struct {
	ID       uint   `json:"id"`
	Phone    string `json:"phone"`
	Password string `json:"-"`
}

type AuthOptionsMobile struct {
	Roles []string
}

func AuthCustomer() *jwt.GinJWTMiddleware {
	cfg := config.GetAll()

	var customerId uint

	authMiddleware, err := jwt.New(&jwt.GinJWTMiddleware{
		Realm:       "xpdisi-api",
		Key:         []byte(cfg.Jwt.Secret),
		Timeout:     time.Hour * 24,
		MaxRefresh:  time.Hour * 24,
		IdentityKey: "id",
		PayloadFunc: func(data interface{}) jwt.MapClaims {
			if v, ok := data.(*Customer); ok {
				return jwt.MapClaims{
					"ID":    v.ID,
					"id":    v.ID,
					"phone": v.Phone,
				}
			}
			return jwt.MapClaims{}
		},
		IdentityHandler: func(c *gin.Context) interface{} {
			claims := jwt.ExtractClaims(c)
			id, _ := claims["id"].(float64)

			return &Customer{
				ID:    uint(id),
				Phone: claims["phone"].(string),
			}
		},
		Authenticator: func(c *gin.Context) (interface{}, error) {
			var customer Customer
			var values loginCustomerBody

			if err := c.ShouldBind(&values); err != nil {
				return "", jwt.ErrMissingLoginValues
			}

			result := database.DBConn.Where("phone = ?", values.Phone).First(&customer)
			if result.Error != nil {
				return nil, jwt.ErrFailedAuthentication
			}

			customerId = customer.ID

			err := bcrypt.CompareHashAndPassword([]byte(customer.Password), []byte(values.Password))
			if err != nil {
				return nil, jwt.ErrFailedAuthentication
			}

			var customerData database.Customer
			database.DBConn.Where("id = ?", customerId).Find(&customerData)

			return &customer, nil
		},

		Unauthorized: func(c *gin.Context, code int, message string) {
			c.JSON(code, gin.H{
				"code":    code,
				"message": message,
			})
		},
		LoginResponse: func(c *gin.Context, code int, token string, t time.Time) {
			var customer database.Customer
			database.DBConn.First(&customer, customerId)

			c.JSON(http.StatusOK, gin.H{
				"code":    code,
				"message": "login successfully",
				"token":   token,
				"expire":  t.Format(time.RFC3339),
				"ID":      customer.ID,
				"id":      customer.ID,
				"phone":   customer.Phone,
			})
		},
		TokenLookup:   "header: Authorization, query: token, cookie: jwt",
		TokenHeadName: "Bearer",
		TimeFunc:      time.Now,
	})

	if err != nil {
		log.Error("JWT Error:" + err.Error())
	}

	return authMiddleware
}

type Integrator struct {
	ID       uint   `json:"id"`
	Name     string `json:"name"`
	Username string `json:"username"`
	Password string `json:"-"`
}

type loginIntegratorBody struct {
	Username string `form:"username" binding:"required"`
	Password string `form:"password" binding:"required"`
}

func AuthIntegrator() *jwt.GinJWTMiddleware {
	cfg := config.GetAll()

	var integratorId uint

	authMiddleware, err := jwt.New(&jwt.GinJWTMiddleware{
		Realm:       "xpdisi-api",
		Key:         []byte(cfg.Jwt.Secret),
		Timeout:     time.Hour * 24,
		MaxRefresh:  time.Hour * 24,
		IdentityKey: "id",
		PayloadFunc: func(data interface{}) jwt.MapClaims {
			if v, ok := data.(*Integrator); ok {
				return jwt.MapClaims{
					"id":       v.ID,
					"username": v.Username,
					"role":     "integrator",
				}
			}
			return jwt.MapClaims{}
		},
		IdentityHandler: func(c *gin.Context) interface{} {
			claims := jwt.ExtractClaims(c)
			id, _ := claims["id"].(float64)

			return &Integrator{
				ID:       uint(id),
				Username: claims["username"].(string),
			}
		},
		Authenticator: func(c *gin.Context) (interface{}, error) {
			var integrator Integrator
			var values loginIntegratorBody

			if err := c.ShouldBind(&values); err != nil {
				return "", jwt.ErrMissingLoginValues
			}

			result := database.DBConn.Where("username = ?", values.Username).First(&integrator)
			if result.Error != nil {
				return nil, errors.New("username atau password salah")
			}
			integratorId = integrator.ID

			err := bcrypt.CompareHashAndPassword([]byte(integrator.Password), []byte(values.Password))
			if err != nil {
				return nil, errors.New("username atau password salah")
			}

			var integratorData database.Integrator
			database.DBConn.Where("id = ?", integratorId).Find(&integratorData)

			return &integrator, nil
		},

		Unauthorized: func(c *gin.Context, code int, message string) {
			c.JSON(code, gin.H{
				"code":    code,
				"message": message,
			})
		},
		LoginResponse: func(c *gin.Context, code int, token string, t time.Time) {
			var integrator database.Integrator
			database.DBConn.First(&integrator, integratorId)

			c.JSON(http.StatusOK, gin.H{
				"code":    code,
				"message": "login successfully",
				"token":   token,
				"expire":  t.Format(time.RFC3339),
				"id":      integrator.ID,
				"name":    integrator.Name,
			})
		},
		TokenLookup:   "header: Authorization, query: token, cookie: jwt",
		TokenHeadName: "Bearer",
		TimeFunc:      time.Now,
	})

	if err != nil {
		log.Error("JWT Error:" + err.Error())
	}

	return authMiddleware
}
