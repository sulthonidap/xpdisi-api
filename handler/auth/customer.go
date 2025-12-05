package auth

import (
	log "xpdisi.id/api/log"

	jwt "github.com/appleboy/gin-jwt/v2"
	"github.com/gin-gonic/gin"
)

type customerItemWeb struct {
	ID                *int   `json:"ID"`
	RefNo             string `json:"refNo"`
	Phone             string `json:"phone"`
	Fullname          string `json:"fullname"`
	Address           string `json:"address"`
	Benchmark         string `json:"benchmark"`
	Province          string `json:"province"`
	Regency           string `json:"regency"`
	District          string `json:"district"`
	Village           string `json:"village"`
	LocationAddress   string `json:"locationAddress"`
	CreatedAt         string `json:"createdAt"`
	ProvinceID        *int   `json:"provinceID"`
	RegencyID         *int   `json:"regencyID"`
	DistrictID        *int   `json:"districtID"`
	VillageID         *int   `json:"villageID"`
	LocationLatitude  string `json:"locationLatitude"`
	LocationLongitude string `json:"locationLongitude"`
}

func (u *Auth) CustomerProfile(c *gin.Context) {
	claims := jwt.ExtractClaims(c)

	uid := claims["id"]
	var data customerItemWeb
	sqlQuery := `select c.*, c.created_at , p.name AS province,  r.name AS regency, d.name AS district, v.name AS village
		from customers c
		LEFT JOIN provinces p ON p.id = c.province_id
		LEFT JOIN regencies r ON r.id = c.regency_id
		LEFT JOIN districts d ON d.id = c.district_id
		LEFT JOIN villages v ON v.id = c.village_id
		where c.id = ?`
	u.db.Raw(sqlQuery, uid).Scan(&data)
	log.Info(data)

	c.JSON(200, gin.H{
		"data": data,
	})
}
