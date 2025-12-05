package database

import (
	"time"

	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type Order struct {
	gorm.Model
	Status              string          `gorm:"type:varchar(10);default:new" json:"status"`
	PreprocessDate      *time.Time      `gorm:"type:datetime" json:"preprocessdate"`
	ProcessDate         *time.Time      `gorm:"type:datetime" json:"processdate"`
	TaskedDate          *time.Time      `gorm:"type:datetime" json:"taskeddate"`
	AssignedDate        *time.Time      `gorm:"type:datetime" json:"assigneddate"`
	PickupDate          *time.Time      `gorm:"type:datetime" json:"pickupdate"`
	FinishDate          *time.Time      `gorm:"type:datetime" json:"finishdate"`
	RefNo               string          `gorm:"type:varchar(45)" json:"refNo" form:"refNo"`
	Address             string          `gorm:"type:text" json:"address"`
	Benchmark           string          `gorm:"type:text" json:"benchmark"`
	MitraID             *int            `gorm:"uniqueIndex:idx_queue_unique;type:int(10)" json:"mitraID"`
	Resi                string          `gorm:"type:varchar(100)" json:"resi"`
	Name                string          `gorm:"type:varchar(100)" json:"name"`
	Phone               string          `gorm:"type:varchar(20)" json:"phone"`
	MitraProductID      *int            `gorm:"type:int(10)" json:"product" form:"product"`
	MitraTierID         *int            `gorm:"type:int(10)" json:"tier" form:"tier"`
	ProductPrice        decimal.Decimal `gorm:"NOT NULL" sql:"type:decimal(20,8);" json:"productPrice"`
	CourierPrice        decimal.Decimal `gorm:"NOT NULL" sql:"type:decimal(20,8);" json:"courierPrice"`
	PaymentToken        string          `json:"paymentToken"` // Payment Token, Token from payment gateway
	IsPaid              bool            `gorm:"NOT NULL;default:FALSE" json:"isPaid"`
	PaymentDate         *time.Time      `gorm:"type:datetime" json:"paymentDate"`
	PaymentType         *string         `json:"paymentType"` // Specific payment method from midtrans
	VABank              string          `json:"vaBank"`      // virtual account bank
	Handover            bool            `gorm:"NOT NULL;default:FALSE" json:"handover"`
	HandoverDate        *time.Time      `gorm:"type:datetime" json:"handoverdate"`
	UserID              *int            `gorm:"type:int(10) unsigned;index" json:"userID" form:"userId"`
	Reason              string          `gorm:"type:varchar(100)" json:"reason"` // Reason package is returned
	Description         string          `gorm:"type:text" json:"description"`    // Description delivery is finished
	Photo               string          `gorm:"type:varchar(100)" json:"photo"`
	Latitude            string          `gorm:"type:varchar(50)" json:"latitude"`
	Longitude           string          `gorm:"type:varchar(50)" json:"longitude"`
	CoordinateAddress   string          `gorm:"type:text" json:"coordinateAddress"`        // Location address from geotag photo
	LocationAddress     string          `gorm:"type:text" json:"locationAddress"`          // Location Address from Google Maps
	LocationLatitude    string          `gorm:"type:varchar(50)" json:"locationLatitude"`  // Latitude Location Customer
	LocationLongitude   string          `gorm:"type:varchar(50)" json:"locationLongitude"` // Longitude Location Customer
	Accepted            bool            `gorm:"NOT NULL;default:FALSE" json:"accepted"`
	AcceptedDate        *time.Time      `gorm:"type:datetime" json:"accepteddate"`
	Queue               string          `gorm:"uniqueIndex:idx_queue_unique;type:varchar(100)" json:"queue"`
	QueueDate           *time.Time      `gorm:"uniqueIndex:idx_queue_unique;type:datetime" json:"queueDate"`
	ProvinceID          *int            `gorm:"type:int(10) unsigned;index" json:"provinceID" form:"provinceID"`
	RegencyID           *int            `gorm:"type:int(10) unsigned;index" json:"regencyID" form:"regencyID"`
	DistrictID          *int            `gorm:"type:int(10) unsigned;index" json:"districtID" form:"districtID"`
	VillageID           *int            `gorm:"type:int(10) unsigned;index" json:"villageID" form:"villageID"`
	Payment             string          `gorm:"type:varchar(100)" json:"payment"` // Payment method for cash or cashless
	Patient             string          `gorm:"type:varchar(100)" json:"patient"` // Patient type
	RegNum              string          `gorm:"type:varchar(100)" json:"regnum"`  // transaction settlement number
	Sending             bool            `gorm:"NOT NULL;default:FALSE" json:"sending"`
	SendingDate         *time.Time      `gorm:"type:datetime" json:"sendingdate"`
	IsPending           bool            `gorm:"NOT NULL;default:FALSE" json:"isPending"`
	IsPendingReason     string          `gorm:"type:varchar(200)" json:"isPendingReason"`
	PendingDate         *time.Time      `gorm:"type:datetime" json:"pendingdate"`
	SubmitDate          *time.Time      `gorm:"type:datetime" json:"submitdate"`
	PODDate             *time.Time      `gorm:"type:datetime" json:"poddate"` // geotag from proof of delivery
	CustomerID          *int            `gorm:"type:int(10) unsigned;index" json:"customerID" form:"customerId"`
	Feedback            bool            `gorm:"NOT NULL;default:FALSE" json:"feedback" form:"feedback"`
	FeedbackDescription string          `gorm:"type:text" json:"feedback_description" form:"feedback_description"`
	AssignedByID        *int            `gorm:"type:int(10) unsigned;index" json:"assignedByID" form:"assignedById"`
	OrderFrom           string          `gorm:"type:varchar(100)" json:"orderfrom"`
	ProvinceName        string          `gorm:"type:varchar(100)" json:"provinceName"`
	RegencyName         string          `gorm:"type:varchar(100)" json:"regencyName"`
	DistrictName        string          `gorm:"type:varchar(100)" json:"districtName"`
	VillageName         string          `gorm:"type:varchar(100)" json:"villageName"`
	Distance            float64         `gorm:"type:decimal(8,2)" json:"distance"`
	Departement         string          `form:"department" json:"department"`
	IsVoid              bool            `gorm:"NOT NULL;default:FALSE" json:"isVoid"`
	VoidReason          string          `gorm:"type:varchar(200)" json:"voidReason" form:"voidReason"`
	VoidedAt            *time.Time      `gorm:"type:datetime" json:"voidedAt"`
	MitraFarmasiID      *int            `gorm:"type:int(10) unsigned;index" json:"mitraFarmasiID"`
	MitraFarmasiPoliID  *int            `gorm:"type:int(10) unsigned;index" json:"mitraFarmasiPoliID" form:"mitraFarmasiPoliId"`
	IsLab               bool            `gorm:"NOT NULL;default:FALSE" json:"isLab"`
	SampleCount         int             `gorm:"type:int(10)" json:"sampleCount"`
	CoolerboxSize       string          `gorm:"type:varchar(100)" json:"coolerboxSize"`
	CancelReason        string          `gorm:"type:varchar(200)" json:"cancelReason"`
	CancelDate          *time.Time      `gorm:"type:datetime" json:"cancelDate"`
	IsExpress           bool            `gorm:"NOT NULL;default:FALSE" json:"isExpress"`
	IsNextDay           bool            `gorm:"NOT NULL;default:FALSE" json:"isNextDay"`
	BIC                 string          `gorm:"type:varchar(100)" json:"bic"`
	DeliveryNo          string          `gorm:"type:varchar(100)" json:"delivery_no"`
	NoVisit             string          `gorm:"type:varchar(100)" json:"no_visit"`
	IsSendtoIntegrator  bool            `gorm:"NOT NULL;default:FALSE" json:"isSendtoIntegrator"`

	Mitra            Mitra
	Province         Province
	Regency          Regency
	District         District
	Village          Village
	MitraProduct     MitraProduct
	MitraTier        MitraTier
	User             User
	AssignedBy       User
	Customer         Customer
	MitraFarmasi     MitraFarmasi
	MitraFarmasiPoli MitraFarmasiPoli
}

type OrderFeedback struct {
	gorm.Model
	OrderID int    `gorm:"type:int(10) unsigned;index" json:"orderID"`
	Comment string `gorm:"type:text" json:"comment"`

	Order Order
}
