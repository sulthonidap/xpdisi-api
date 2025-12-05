package auth

import (
	jwt "github.com/appleboy/gin-jwt/v2"
	"github.com/gin-gonic/gin"
)

type profileItemWeb struct {
	ID             *int   `json:"ID"`
	Username       string `json:"username"`
	Fullname       string `json:"fullname"`
	Active         bool   `json:"active"`
	Coordinator    bool   `json:"coordinator"`
	Phone          string `json:"phone"`
	Role           string `json:"role"`
	Avatar         string `json:"avatar"`
	Mitraactive    bool   `json:"mitraactive"`
	Mitraname      string `json:"mitraname"`
	Mitraaddress   string `json:"mitraaddress"`
	Mitralatitude  string `json:"mitralatitude"`
	Mitralongitude string `json:"mitralongitude"`
	Form           string `json:"form"`
	ForceCpw       bool   `json:"forceCpw"`
	MitraID        string `json:"mitraid"`
	MitraFarmasiID string `json:"mitrafarmasiid"`
}

func (u *Auth) Profile(c *gin.Context) {
	claims := jwt.ExtractClaims(c)

	uid := claims["id"]
	var data profileItemWeb
	sqlQuery := `select u.*, m.active AS mitraactive, m.name AS mitraname, m.address AS mitraaddress,
		m.latitude AS mitralatitude, m.longitude AS mitralongitude, m.form_type AS form,m.id as mitraid, u.mitra_farmasi_id as mitrafarmasiid
		from users u
		LEFT JOIN mitras m ON m.id = u.mitra_id
		where u.id = ?`
	u.db.Raw(sqlQuery, uid).Scan(&data)

	c.JSON(200, gin.H{
		"data": data,
	})
}
