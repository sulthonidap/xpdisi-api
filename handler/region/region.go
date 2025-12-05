package region

import (
	"net/http"

	log "xpdisi.id/api/log"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"xpdisi.id/api/database"
)

type Region struct {
	db *gorm.DB
}

func NewRegion(db *gorm.DB) *Region {
	return &Region{
		db: db,
	}
}

// ListProvince list all province
func (u *Region) ListProvince(c *gin.Context) {
	var provinces []database.Province
	err := u.db.Select("id, name").
		Order("name").
		Find(&provinces).Error
	if err != nil {
		log.Error(err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "data": provinces})
}

// ListRegency list regency by province
func (u *Region) ListRegency(c *gin.Context) {
	var regencies []database.Regency
	sql := u.db
	q := c.Request.URL.Query()
	if province, ok := q["province"]; ok {
		sql = sql.Where("province_id = ?", province[0])
	}

	err := sql.Order("name").
		Find(&regencies).Error
	if err != nil {
		log.Error(err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "data": regencies})
}

// ListDistrict list district by regency
func (u *Region) ListDistrict(c *gin.Context) {
	var districts []database.District
	sql := u.db
	q := c.Request.URL.Query()
	if regency, ok := q["regency"]; ok {
		sql = sql.Where("regency_id = ?", regency[0])
	}

	err := sql.Order("name").
		Find(&districts).Error
	if err != nil {
		log.Error(err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "data": districts})
}

// ListVillage list village by district
func (u *Region) ListVillage(c *gin.Context) {
	var villages []database.Village
	sql := u.db
	q := c.Request.URL.Query()
	if district, ok := q["district"]; ok {
		sql = sql.Where("district_id = ?", district[0])
	}

	err := sql.Order("name").
		Find(&villages).Error
	if err != nil {
		log.Error(err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "data": villages})
}
