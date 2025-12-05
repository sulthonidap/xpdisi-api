package mitra

import (
	"net/http"

	jwt "github.com/appleboy/gin-jwt/v2"
	"github.com/gin-gonic/gin"
)

type listMitraIntegrator struct {
	Name       string `json:"name"`
	Slug       string `json:"slug"`
	Address    string `json:"address"`
	Phone      string `json:"phone"`
	Active     bool   `json:"active"`
	Logo       string `json:"logo"`
	FormType   string `json:"formType"`
	Integrator string `json:"integrator"`
	LabelType  string `json:"labelType"`
}

func (m *Mitra) ListMitraIntegrator(c *gin.Context) {
	var mitras []listMitraIntegrator
	province := c.Query("province")
	claims := jwt.ExtractClaims(c)

	sql := m.db.Table("mitras AS m")
	if province != "" {
		sql = sql.Where("m.province_id = ?", province)
	}

	sql = sql.Where("m.integrator_id = ?", claims["id"])

	err := sql.Select("m.id, m.name, m.address, m.slug, m.phone, m.active, m.logo, m.form_type, m.label_type, i.name as integrator").
		Joins("LEFT JOIN integrators i ON i.id = m.integrator_id").
		Order("m.id desc").
		Find(&mitras).Error

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": http.StatusInternalServerError, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "data": mitras})
}
