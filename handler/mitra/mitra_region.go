package mitra

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"xpdisi.id/api/database"
)

type addRegionBody struct {
	VillageID  int `form:"villageId"`
	ProvinceID int `form:"provinceId"`
	RegencyID  int `form:"regencyId"`
	DistrictID int `form:"districtId"`
	MitraID    int `form:"mitraId"`
}

type MitraVillage struct {
	gorm.Model
	MitraID    int
	DistrictID int
	VillageID  int
}

func (m *Mitra) SelectMitraRegion(c *gin.Context) {
	var form addRegionBody

	if err := c.ShouldBind(&form); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	province := ProvinceCheck(form.MitraID, form.ProvinceID)
	if province == false {
		mitraProvince := database.MitraProvince{
			MitraID:    form.MitraID,
			ProvinceID: form.ProvinceID,
		}
		err := database.DBConn.Create(&mitraProvince).Error
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
	}

	regency := RegencyCheck(form.MitraID, form.RegencyID)
	if regency == false {
		mitraRegency := database.MitraRegency{
			MitraID:    form.MitraID,
			ProvinceID: form.ProvinceID,
			RegencyID:  form.RegencyID,
		}
		err := database.DBConn.Create(&mitraRegency).Error
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
	}

	district := DistrictCheck(form.MitraID, form.DistrictID)
	if district == false {
		mitraDistrict := database.MitraDistrict{
			MitraID:    form.MitraID,
			RegencyID:  form.RegencyID,
			DistrictID: form.DistrictID,
		}
		err := database.DBConn.Create(&mitraDistrict).Error
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
	}

	village := VillageCheck(form.MitraID, form.VillageID)
	if village == false {
		mitraVillage := database.MitraVillage{
			MitraID:    form.MitraID,
			DistrictID: form.DistrictID,
			VillageID:  form.VillageID,
		}

		err := database.DBConn.Create(&mitraVillage).Error
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Region successfully added",
	})
}

// ---------------------------------------------------------------------------------------------------------------

func ProvinceCheck(mitra_id int, province_id int) bool {
	var count int64
	database.DBConn.
		Table("mitra_provinces mp").
		Where("mp.mitra_id = ?", mitra_id).
		Where("mp.province_id = ?", province_id).
		Count(&count)

	return count > 0
}

func RegencyCheck(mitra_id int, regency_id int) bool {
	var count int64
	database.DBConn.
		Table("mitra_regencies mr").
		Where("mr.mitra_id = ?", mitra_id).
		Where("mr.regency_id = ?", regency_id).
		Count(&count)

	return count > 0
}

func DistrictCheck(mitra_id int, district_id int) bool {
	var count int64
	database.DBConn.
		Table("mitra_districts md").
		Where("md.mitra_id = ?", mitra_id).
		Where("md.district_id = ?", district_id).
		Count(&count)

	return count > 0
}

func VillageCheck(mitra_id int, village_id int) bool {
	var count int64
	database.DBConn.
		Table("mitra_villages mv").
		Where("mv.mitra_id = ?", mitra_id).
		Where("mv.village_id = ?", village_id).
		Count(&count)

	return count > 0
}

// ---------------------------------------------------------------------------------------------------------------

func (m *Mitra) ListProvinceByMitra(c *gin.Context) {
	var province []database.MitraProvince
	err := database.DBConn.
		Where("mitra_id = ?", c.Params.ByName("mitraId")).
		Preload("Province").
		Find(&province).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "data": province})
}

func (m *Mitra) ListRegencyByMitra(c *gin.Context) {
	var regency []database.MitraRegency
	sql := database.DBConn
	q := c.Request.URL.Query()
	if province, ok := q["province"]; ok {
		sql = sql.Where("province_id = ?", province[0])
	}
	if mitra, ok := q["mitra"]; ok {
		sql = sql.Where("mitra_id = ?", mitra[0])
	}
	err := sql.Preload("Regency").Find(&regency).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "data": regency})
}

func (m *Mitra) ListDistrictByMitra(c *gin.Context) {
	var district []database.MitraDistrict
	sql := database.DBConn
	q := c.Request.URL.Query()
	if regency, ok := q["regency"]; ok {
		sql = sql.Where("regency_id = ?", regency[0])
	}
	if mitra, ok := q["mitra"]; ok {
		sql = sql.Where("mitra_id = ?", mitra[0])
	}
	err := sql.Preload("District").Find(&district).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "data": district})
}

func (m *Mitra) ListVillageByMitra(c *gin.Context) {
	var village []database.MitraVillage
	sql := database.DBConn
	q := c.Request.URL.Query()
	if district, ok := q["district"]; ok {
		sql = sql.Where("district_id = ?", district[0])
	}
	if mitra, ok := q["mitra"]; ok {
		sql = sql.Where("mitra_id = ?", mitra[0])
	}
	err := sql.Preload("Village").Find(&village).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": http.StatusOK, "data": village})
}

func (u *Mitra) DeleteVillageByMitra(c *gin.Context) {
	// Get parameters from request
	mitraID, err := strconv.Atoi(c.Param("mitraId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid mitraId parameter"})
		return
	}

	villageID, err := strconv.Atoi(c.Param("villageId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid villageId parameter"})
		return
	}

	// Validate parameters
	if mitraID <= 0 || villageID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid mitraId or villageId"})
		return
	}

	// Connect to the database
	db := database.DBConn

	// Find the record in the mitra_villages table
	var mitraVillage database.MitraVillage
	result := db.Unscoped().Where("mitra_id = ? AND village_id = ?", mitraID, villageID).Delete(&mitraVillage)

	// Check if the record exists
	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Record not found"})
		return
	}

	// Delete the record
	// db.Delete(&mitraVillage)

	c.JSON(http.StatusOK, gin.H{"message": "Record deleted successfully"})
}
