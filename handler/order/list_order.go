package order

import (
	"fmt"
	"net/http"
	"time"

	jwt "github.com/appleboy/gin-jwt/v2"
	"github.com/gin-gonic/gin"
	"xpdisi.id/api/database"
)

type listOrderItem struct {
	ID                 int64
	CreatedAt          string `json:"createdAt"`
	UpdatedAt          string `json:"updatedAt"`
	Status             string `json:"status"`
	PreprocessDate     string `json:"preprocessDate"`
	ProcessDate        string `json:"processDate"`
	TaskedDate         string `json:"taskedDate"`
	AssignedDate       string `json:"assignedDate"`
	PickupDate         string `json:"pickupDate"`
	FinishDate         string `json:"finishDate"`
	CancelDate		   string `json:"cancelDate"`
	RefNo              string `json:"refNo"`
	Address            string `json:"address"`
	Benchmark          string `json:"benchmark"`
	Resi               string `json:"resi"`
	Name               string `json:"name"`
	Phone              string `json:"phone"`
	IsPaid             bool   `json:"isPaid"`
	ProductName        string `json:"productName"`
	MitraName          string `json:"mitraName"`
	MitraPhone         string `json:"mitraPhone"`
	CourierId          int    `json:"courierId"`
	CourierName        string `json:"courierName"`
	Accepted           bool   `json:"accepted"`
	Logo               string `json:"logo"`
	Queue              string `json:"queue"`
	FLabel             string `json:"f_Label"`
	Regency            string `json:"regency"`
	District           string `json:"district"`
	Village            string `json:"village"`
	Paid               bool   `json:"paid"`
	Sending            bool   `json:"sending"`
	SendingDate        string `json:"sendingDate"`
	IsPending          bool   `json:"isPending"`
	IsPendingReason    string `json:"isPendingReason"`
	PendingDate        string `json:"pendingDate"`
	Payment            string `json:"payment"`
	ProductPrice       string `json:"productPrice"`
	LabelType          string `json:"labelType"`
	LocationAddress    string `json:"locationAddress"`
	LocationLatitude   string `json:"locationLatitude"`
	LocationLongitude  string `json:"locationLongitude"`
	Feedback           bool   `json:"feedback"`
	RegNum             string `json:"regnum"`
	MitraLattitude     string `json:"mitraLatitude"`
	MitraLongitude     string `json:"mitraLongitude"`
	Distance           string `json:"distance"`
	IsLab              bool   `json:"isLab"`
	IsExpress          bool   `json:"isExpress"`
	IsNextDay          bool   `json:"isNextDay"`
	IsSendtoIntegrator bool   `json:"isSendtoIntegrator"`
}

func (u *Order) ListOrder(c *gin.Context) {
	var result []listOrderItem

	status := c.QueryArray("status")
	dateStatus := c.Query("dateStatus")
	dateStart := c.Query("date-start")
	dateEnd := c.Query("date-end")
	mitraId := c.Query("mitraId")
	resi := c.Query("resi")
	stagnant := c.Query("stagnant")
	paid := c.Query("paid")
	sending := c.Query("sending")
	pending := c.Query("pending")
	isLab := c.Query("isLab")

	// Get list order
	sql := u.db.Table("orders AS o")
	sql.Select(`o.distance, o.id, o.created_at, o.updated_at, o.payment, o.is_pending, o.is_pending_reason, o.is_lab, o.is_express, o.is_next_day, o.pending_date, o.feedback, o.reg_num,
	o.status, o.preprocess_date, o.process_date, o.tasked_date, o.resi, o.accepted, o.queue, r.name as regency, d.name as district, 
	v.name as village, o.location_address, o.location_latitude, o.location_longitude,
	o.assigned_date, o.pickup_date, o.finish_date, o.cancel_date, o.ref_no, o.name, o.address, o.phone, o.is_paid as is_paid, m.f_label as f_label, o.benchmark, o.is_paid as paid,
	p.name as product_name, o.product_price as product_price, m.label_type as label_type , m.name as mitra_name, m.latitude as mitra_lattitude, m.longitude as mitra_longitude ,m.phone as mitra_phone, m.logo as logo, u.id as courier_id, u.fullname as courier_name,
	o.sending, o.sending_date, o.is_sendto_integrator`)
	sql.Joins("LEFT JOIN mitras m ON m.id = o.mitra_id")
	sql.Joins("LEFT JOIN regencies r ON r.id = o.regency_id")
	sql.Joins("LEFT JOIN districts d ON d.id = o.district_id")
	sql.Joins("LEFT JOIN villages v ON v.id = o.village_id")
	sql.Joins("LEFT JOIN mitra_products mp ON mp.id = o.mitra_product_id")
	sql.Joins("LEFT JOIN products p ON p.id = mp.product_id")
	sql.Joins("LEFT JOIN users u ON u.id = o.user_id")
	sql.Order("o.updated_at desc")

	if stagnant == "true" {
		sql.Where("CURDATE() >= DATE_ADD(o.process_date, INTERVAL 3 DAY)")
		sql.Where("finish_date IS NULL")
		sql.Where("status != 'delivered'")
		sql.Where("status != 'returned'")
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

		if dateStatus == "true" {
			switch status[0] {
			case "preprocess":
				sql.Where("o.preprocess_date BETWEEN ? AND ?", dateStart, dateEnd)
			case "process":
				sql.Where("o.process_date BETWEEN ? AND ?", dateStart, dateEnd)
			case "tasked":
				sql.Where("o.tasked_date BETWEEN ? AND ?", dateStart, dateEnd)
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
			sql.Where("o.is_paid = TRUE ")
		} else {
			sql.Where("o.is_paid = FALSE")
		}
	}

	claims := jwt.ExtractClaims(c)

	mitraIDFloat, _ := claims["mitraID"].(float64)
	mitraID := int(mitraIDFloat)

	if mitraId != "" {
		if mitraId == "all" {
			sql.Where("o.mitra_id IS NOT NULL")
		} else {
			sql.Where("o.mitra_id = ?", mitraId)
		}
	}

	if mitraID != 0 && claims["role"] == "mitra" || claims["role"] == "mitmanajemen" {
		if len(status) == 1 && status[0] == "preprocess" {
			if paid == "true" {
				sql.Where("o.is_paid = TRUE")
			} else {
				sql.Where("o.is_paid = FALSE")
			}
		}

		sql.Where(
			u.db.Where(
				u.db.Where("o.mitra_id = ?", mitraID),
			),
		)
	}

	if claims["role"] == "cco" || claims["role"] == "operasional-mitra" {
		if len(status) == 1 && status[0] == "preprocess" {
			if paid == "true" {
				sql.Where("o.is_paid = TRUE")
			} else if paid == "false" {
				sql.Where("o.is_paid = FALSE AND o.payment = 'Tunai' AND o.isLab = ?", isLab)
			}
		}

		sql.Where(
			u.db.Where(
				u.db.Where("o.mitra_id = ?", mitraID),
			),
		)
	}

	if claims["role"] == "kurir" {
		if len(status) == 1 && status[0] == "pickup" {
			if sending == "true" {
				sql.Where("o.sending = TRUE")
			} else {
				sql.Where("o.sending = FALSE")
			}
		}

		if len(status) == 1 && status[0] == "pickup" {
			if pending == "true" {
				sql.Where("o.is_pending = TRUE")
			} else {
				sql.Where("o.is_pending = FALSE")
			}
		}

		sql.Where("o.user_id = ?", claims["id"])
	}

	// Before getting the results, soft delete old unpaid preprocess orders
	if len(status) > 0 && status[0] == "preprocess" {
		// Hard delete orders that are preprocess, unpaid, and older than 24 hours
		deleteQuery := u.db.Table("orders").
			Where("status = 'preprocess' AND is_paid = FALSE").
			Where("created_at < DATE_SUB(NOW(), INTERVAL 24 HOUR)").
			Unscoped().
			Delete(&struct{}{})

		if deleteQuery.Error != nil {
			fmt.Printf("Error deleting old unpaid orders: %v\n", deleteQuery.Error)
		}
	}

	sql.Find(&result)

	c.JSON(http.StatusOK, gin.H{
		"data": result,
	})
}

func (u *Order) ListActiveOrders(c *gin.Context) {
	now := time.Now()
	firstOfMonth := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	var orders []database.Order
	err := u.db.Preload("User").Preload("Mitra").Where(
		"status NOT IN ? AND NOT (status = ? AND is_paid = ?) AND created_at >= ?",
		[]string{"returned", "delivered", "canceled"}, "preprocess", false, firstOfMonth,
	).Find(&orders).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"total":  len(orders),
		"orders": orders,
	})
}
