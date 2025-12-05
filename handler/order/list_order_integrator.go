package order

import (
	"net/http"
	"time"

	jwt "github.com/appleboy/gin-jwt/v2"
	"github.com/gin-gonic/gin"
)

type listOrderIntegratorItem struct {
	ID                 int64
	CreatedAt          string `json:"createdAt"`
	UpdatedAt          string `json:"updatedAt"`
	Status             string `json:"status"`
	PreprocessDate     string `json:"preprocessDate"`
	ProcessDate        string `json:"processDate"`
	AssignedDate       string `json:"assignedDate"`
	PickupDate         string `json:"pickupDate"`
	FinishDate         string `json:"finishDate"`
	RefNo              string `json:"refNo"`
	Address            string `json:"address"`
	Benchmark          string `json:"benchmark"`
	Resi               string `json:"resi"`
	Name               string `json:"name"`
	Phone              string `json:"phone"`
	IsPaid             bool   `json:"isPaid"`
	IsVoid             bool   `json:"isVoid"`
	ProductName        string `json:"productName"`
	MitraName          string `json:"mitraName"`
	MitraPhone         string `json:"mitraPhone"`
	IsSendtoIntegrator bool   `json:"isSendtoIntegrator"`
}

func (u *Order) ListOrderIntegrator(c *gin.Context) {
	claims := jwt.ExtractClaims(c)
	slug := c.Query("slug")

	role := claims["role"].(string)
	if role != "integrator" {
		c.JSON(http.StatusForbidden, gin.H{
			"message": "Unauthorized",
		})
		return
	}
	if slug == "" {
		c.JSON(http.StatusNotFound, gin.H{
			"message": "Slug not found",
		})
		return
	}

	var result []listOrderIntegratorItem

	status := c.QueryArray("status")
	dateStatus := c.Query("dateStatus")
	dateStart := c.Query("date-start")
	dateEnd := c.Query("date-end")
	resi := c.Query("resi")
	paid := c.Query("paid")
	void := c.Query("void")

	// Get list order by integrator
	sql := u.db.Table("orders AS o")
	sql.Select(`o.id, o.created_at, o.updated_at, o.payment, o.is_pending, o.is_pending_reason, o.pending_date, o.feedback, 
	o.status, o.preprocess_date, o.process_date, o.resi, o.accepted, o.queue, r.name as regency, d.name as district, 
	v.name as village, o.location_address, o.location_latitude, o.location_longitude,
	o.assigned_date, o.pickup_date, o.finish_date, o.ref_no, o.name, o.address, o.phone, o.is_paid as is_paid, m.f_label as f_label, o.benchmark, o.is_paid as paid, o.is_void as is_void,
	p.name as product_name, mp.price as product_price, m.label_type as label_type , m.name as mitra_name, m.phone as mitra_phone, m.logo as logo, u.id as courier_id, u.fullname as courier_name,
	o.sending, o.sending_date, o.is_sendto_integrator`)
	sql.Joins("LEFT JOIN mitras m ON m.id = o.mitra_id")
	sql.Joins("LEFT JOIN regencies r ON r.id = o.regency_id")
	sql.Joins("LEFT JOIN districts d ON d.id = o.district_id")
	sql.Joins("LEFT JOIN villages v ON v.id = o.village_id")
	sql.Joins("LEFT JOIN mitra_products mp ON mp.id = o.mitra_product_id")
	sql.Joins("LEFT JOIN products p ON p.id = mp.product_id")
	sql.Joins("LEFT JOIN users u ON u.id = o.user_id")
	sql.Order("o.updated_at desc")

	if slug != "" {
		sql.Where("m.slug = ?", slug)
	}
	if resi != "" {
		sql.Where("o.resi = ?", resi)
	}

	if len(status) > 0 {
		sql.Where("o.status IN ?", status)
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
		// add time to dateStart
		dateStart = dateStart + " 00:00:00"
		// add time to dateEnd
		dateEnd = dateEnd + " 23:59:59"

		if dateStatus == "true" {
			switch status[0] {
			case "preprocess":
				sql.Where("o.preprocess_date BETWEEN ? AND ?", dateStart, dateEnd)
			case "process":
				sql.Where("o.process_date BETWEEN ? AND ?", dateStart, dateEnd)
			case "assigned":
				sql.Where("o.assigned_date BETWEEN ? AND ?", dateStart, dateEnd)
			case "pickup":
				sql.Where("o.pickup_date BETWEEN ? AND ?", dateStart, dateEnd)
			case "delivered":
				sql.Where("o.finish_date BETWEEN ? AND ?", dateStart, dateEnd)
			case "returned":
				sql.Where("o.finish_date BETWEEN ? AND ?", dateStart, dateEnd)
			default:
				sql.Where("o.created_at BETWEEN ? AND ?", dateStart, dateEnd)
			}
		} else {
			sql.Where("o.created_at BETWEEN ? AND ?", dateStart, dateEnd)
		}
	}

	if len(status) == 1 && status[0] == "preprocess" {
		if paid == "true" {
			sql.Where("o.is_paid = TRUE")
		} else {
			sql.Where("o.is_paid = FALSE")
		}
	}

	if void == "1" {
		sql.Where("o.is_void = TRUE")
	}
	if void == "0" {
		sql.Where("o.is_void = FALSE")
	}

	err := sql.Find(&result).Error

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": http.StatusInternalServerError, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": result,
	})
}
