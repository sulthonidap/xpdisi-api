package customer

import (
	"net/http"

	log "xpdisi.id/api/log"

	"github.com/gin-gonic/gin"
)

type listMitra struct {
	ID       int64
	Name     string `json:"name"`
	Slug     string `json:"slug"`
	Address  string `json:"address"`
	Phone    string `json:"phone"`
	Active   bool   `json:"active"`
	Logo     string `json:"logo"`
	FormType string `json:"formType"`
}

func (u *Customer) ListMitra(c *gin.Context) {
	var mitras []listMitra

	sql := u.db.Table("mitras AS m")

	err := sql.Select("m.id, m.name, m.address, m.slug, m.phone, m.active, m.logo, m.form_type").
		Order("m.id desc").
		Find(&mitras).Error

	if err != nil {
		log.Error(err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "data": mitras})
}
