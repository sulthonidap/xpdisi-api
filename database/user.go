package database

import (
	"gorm.io/gorm"
)

// User model
type User struct {
	gorm.Model
	Username       string `gorm:"NOT NULL" json:"username"`
	Fullname       string `gorm:"NOT NULL" json:"fullname"`
	Active         bool   `gorm:"NOT NULL;default:TRUE" json:"active"`
	Coordinator    bool   `gorm:"NOT NULL;default:FALSE" json:"coordinator"`
	Phone          string `json:"phone"`
	Password       string `gorm:"NOT NULL" json:"-" form:"password"`
	Role           string `gorm:"type:varchar(255); NOT NULL" json:"role"`
	MitraID        *int   `gorm:"type:int(10) unsigned;index" json:"mitraID"`
	IntegratorID   *int   `gorm:"type:int(10) unsigned;index" json:"integratorID"`
	MitraFarmasiID *int   `gorm:"type:int(10) unsigned;index" json:"mitraFarmasiID"`
	Pkwt           bool   `gorm:"NOT NULL;default:FALSE" json:"pkwt"`
	ForceCpw       bool   `gorm:"NOT NULL;default:FALSE" json:"forceCpw"`
	// LastCpw     *time.Time `gorm:"type:datetime;default:current_timestamp" json:"lastCpw" form:"lastCpw"`
	Avatar string `json:"avatar"`

	Mitra      Mitra
	Integrator Integrator
}

type CourierMitra struct {
	gorm.Model
	UserID  *int `gorm:"type:int(10) unsigned;index" json:"userID"`
	MitraID *int `gorm:"type:int(10) unsigned;index" json:"mitraID"`

	User  User
	Mitra Mitra
}

type CcoTarget struct {
	gorm.Model
	UserID      int `gorm:"type:int(10) unsigned;NOT NULL;index" json:"userID"`
	Month       int `gorm:"type:int(10) unsigned;NOT NULL;index" json:"month"`
	Year        int `gorm:"type:int(10) unsigned;NOT NULL;index" json:"year"`
	TargetOrder int `gorm:"type:int(10) unsigned;NOT NULL" json:"targetOrder"`

	User User `json:"user"`
}

// MitraPayrollConfig - Konfigurasi payroll per mitra
type MitraPayrollConfig struct {
	gorm.Model
	MitraID                  int     `gorm:"type:int(10) unsigned;NOT NULL;index" json:"mitraID"`
	Gapok                    float64 `gorm:"type:decimal(15,2);NOT NULL;default:0" json:"gapok"`           // Gaji Pokok
	CommissionPerTransaction float64 `gorm:"type:decimal(15,2);default:0" json:"commissionPerTransaction"` // Komisi per transaksi
	BonusPerTransaction      float64 `gorm:"type:decimal(15,2);default:0" json:"bonusPerTransaction"`      // Bonus per transaksi
	AttendanceIncentive      float64 `gorm:"type:decimal(15,2);default:0" json:"attendanceIncentive"`      // Insentif kehadiran per hari
	OvertimeIncentive        float64 `gorm:"type:decimal(15,2);default:0" json:"overtimeIncentive"`        // Insentif lembur per jam
	InternetIncentive        float64 `gorm:"type:decimal(15,2);default:0" json:"internetIncentive"`        // Insentif internet
	ParkingSubsidy           float64 `gorm:"type:decimal(15,2);default:0" json:"parkingSubsidy"`           // Subsidi parkir
	DeliveryBonus            float64 `gorm:"type:decimal(15,2);default:0" json:"deliveryBonus"`            // Bonus pengiriman
	IsActive                 bool    `gorm:"NOT NULL;default:TRUE" json:"isActive"`                        // Status aktif

	Mitra Mitra `json:"mitra"`
}

// CcoPayrollRange - Payroll dengan range periode fleksibel
type CcoPayrollRange struct {
	gorm.Model
	UserID             int     `gorm:"type:int(10) unsigned;NOT NULL;index" json:"userID"`
	MitraID            int     `gorm:"type:int(10) unsigned;NOT NULL;index" json:"mitraID"`
	RangeStart         string  `gorm:"type:date;NOT NULL" json:"rangeStart"`                     // Tanggal mulai range
	RangeEnd           string  `gorm:"type:date;NOT NULL" json:"rangeEnd"`                       // Tanggal akhir range
	TotalTransactions  int     `gorm:"type:int(10) unsigned;default:0" json:"totalTransactions"` // Total transaksi dalam range
	TotalWorkDays      int     `gorm:"type:int(10) unsigned;default:0" json:"totalWorkDays"`     // Total hari kerja
	TotalWorkHours     float64 `gorm:"type:decimal(5,2);default:0" json:"totalWorkHours"`        // Total jam kerja
	TotalOvertimeHours float64 `gorm:"type:decimal(5,2);default:0" json:"totalOvertimeHours"`    // Total jam lembur
	Gapok              float64 `gorm:"type:decimal(15,2);default:0" json:"gapok"`                // Gaji pokok
	CommissionIncome   float64 `gorm:"type:decimal(15,2);default:0" json:"commissionIncome"`     // Pendapatan komisi
	BonusIncome        float64 `gorm:"type:decimal(15,2);default:0" json:"bonusIncome"`          // Pendapatan bonus
	AttendanceIncome   float64 `gorm:"type:decimal(15,2);default:0" json:"attendanceIncome"`     // Pendapatan kehadiran
	OvertimeIncome     float64 `gorm:"type:decimal(15,2);default:0" json:"overtimeIncome"`       // Pendapatan lembur
	InternetIncome     float64 `gorm:"type:decimal(15,2);default:0" json:"internetIncome"`       // Insentif internet
	ParkingIncome      float64 `gorm:"type:decimal(15,2);default:0" json:"parkingIncome"`        // Subsidi parkir
	DeliveryIncome     float64 `gorm:"type:decimal(15,2);default:0" json:"deliveryIncome"`       // Bonus pengiriman
	TotalIncome        float64 `gorm:"type:decimal(15,2);default:0" json:"totalIncome"`          // Total pendapatan
	TotalDeduction     float64 `gorm:"type:decimal(15,2);default:0" json:"totalDeduction"`       // Total potongan
	TakeHomePay        float64 `gorm:"type:decimal(15,2);default:0" json:"takeHomePay"`          // THP
	Status             string  `gorm:"type:varchar(20);default:'draft'" json:"status"`           // Status: draft, calculated, paid
	Notes              string  `gorm:"type:text" json:"notes"`                                   // Catatan

	User  User  `json:"user"`
	Mitra Mitra `json:"mitra"`
}

// CcoPayrollDaily - Data harian dalam range payroll
type CcoPayrollDaily struct {
	gorm.Model
	PayrollRangeID   int     `gorm:"type:int(10) unsigned;NOT NULL;index" json:"payrollRangeID"`
	UserID           int     `gorm:"type:int(10) unsigned;NOT NULL;index" json:"userID"`
	Date             string  `gorm:"type:date;NOT NULL" json:"date"`                          // Tanggal
	DayName          string  `gorm:"type:varchar(10)" json:"dayName"`                         // Nama hari
	IsHoliday        bool    `gorm:"NOT NULL;default:FALSE" json:"isHoliday"`                 // Hari libur
	IsLeave          bool    `gorm:"NOT NULL;default:FALSE" json:"isLeave"`                   // Izin/cuti
	TransactionCount int     `gorm:"type:int(10) unsigned;default:0" json:"transactionCount"` // Jumlah transaksi
	WorkStartTime    string  `gorm:"type:varchar(10)" json:"workStartTime"`                   // Jam mulai kerja
	WorkEndTime      string  `gorm:"type:varchar(10)" json:"workEndTime"`                     // Jam selesai kerja
	WorkDuration     float64 `gorm:"type:decimal(5,2);default:0" json:"workDuration"`         // Durasi kerja (jam)
	OvertimeHours    float64 `gorm:"type:decimal(5,2);default:0" json:"overtimeHours"`        // Jam lembur
	CommissionIncome float64 `gorm:"type:decimal(15,2);default:0" json:"commissionIncome"`    // Pendapatan komisi hari ini
	BonusIncome      float64 `gorm:"type:decimal(15,2);default:0" json:"bonusIncome"`         // Pendapatan bonus hari ini
	AttendanceIncome float64 `gorm:"type:decimal(15,2);default:0" json:"attendanceIncome"`    // Pendapatan kehadiran hari ini
	OvertimeIncome   float64 `gorm:"type:decimal(15,2);default:0" json:"overtimeIncome"`      // Pendapatan lembur hari ini
	DailyIncome      float64 `gorm:"type:decimal(15,2);default:0" json:"dailyIncome"`         // Total pendapatan hari ini
	Notes            string  `gorm:"type:text" json:"notes"`                                  // Catatan

	PayrollRange CcoPayrollRange `json:"payrollRange"`
	User         User            `json:"user"`
}

// LeaveRequest - Model untuk pengajuan izin/cuti
type LeaveRequest struct {
	gorm.Model
	UserID          int     `gorm:"type:int(10) unsigned;NOT NULL;index" json:"userID"`
	LeaveType       string  `gorm:"type:varchar(20);NOT NULL" json:"leaveType"`              // sakit, cuti, izin
	StartDate       string  `gorm:"type:date;NOT NULL" json:"startDate"`                     // Tanggal mulai
	EndDate         string  `gorm:"type:date;NOT NULL" json:"endDate"`                       // Tanggal selesai
	Duration        int     `gorm:"type:int(10) unsigned;NOT NULL" json:"duration"`          // Durasi dalam hari
	Reason          string  `gorm:"type:text" json:"reason"`                                 // Alasan izin/cuti
	Status          string  `gorm:"type:varchar(20);default:'pending'" json:"status"`        // pending, approved, rejected
	ApprovedBy      *int    `gorm:"type:int(10) unsigned;index" json:"approvedBy"`           // ID admin yang approve
	ApprovedAt      *string `gorm:"type:datetime" json:"approvedAt"`                         // Waktu approval
	RejectionReason string  `gorm:"type:text" json:"rejectionReason"`                        // Alasan penolakan
	SubmittedBy     int     `gorm:"type:int(10) unsigned;NOT NULL;index" json:"submittedBy"` // ID yang submit (cco atau admin)
	IsAdminCreated  bool    `gorm:"NOT NULL;default:FALSE" json:"isAdminCreated"`            // Apakah dibuat oleh admin
	Notes           string  `gorm:"type:text" json:"notes"`                                  // Catatan tambahan

	User      User  `gorm:"foreignKey:UserID" json:"user"`
	Approver  *User `gorm:"foreignKey:ApprovedBy;references:ID" json:"approver"`
	Submitter User  `gorm:"foreignKey:SubmittedBy;references:ID" json:"submitter"`
}

// LeaveBalance - Sisa cuti per user per tahun
type LeaveBalance struct {
	gorm.Model
	UserID         int `gorm:"type:int(10) unsigned;NOT NULL;index" json:"userID"`
	Year           int `gorm:"type:int(10) unsigned;NOT NULL;index" json:"year"`
	TotalLeave     int `gorm:"type:int(10) unsigned;default:0" json:"totalLeave"`     // Total cuti per tahun
	UsedLeave      int `gorm:"type:int(10) unsigned;default:0" json:"usedLeave"`      // Cuti yang sudah digunakan
	RemainingLeave int `gorm:"type:int(10) unsigned;default:0" json:"remainingLeave"` // Sisa cuti
	SickLeave      int `gorm:"type:int(10) unsigned;default:0" json:"sickLeave"`      // Izin sakit
	OtherLeave     int `gorm:"type:int(10) unsigned;default:0" json:"otherLeave"`     // Izin lainnya

	User User `gorm:"foreignKey:UserID" json:"user"`
}

// OvertimeRequest - Model untuk pengajuan lembur CCO
type OvertimeRequest struct {
	gorm.Model
	UserID     int     `gorm:"type:int(10) unsigned;NOT NULL;index" json:"userID"` // CCO yang lembur
	Date       string  `gorm:"type:date;NOT NULL" json:"date"`                     // Tanggal lembur (YYYY-MM-DD)
	Duration   float64 `gorm:"type:decimal(5,2);NOT NULL" json:"duration"`         // Durasi lembur (jam)
	Reason     string  `gorm:"type:text" json:"reason"`                            // Alasan lembur
	Status     string  `gorm:"type:varchar(20);default:'pending'" json:"status"`   // pending, approved, rejected
	ApprovedBy *int    `gorm:"type:int(10) unsigned;index" json:"approvedBy"`      // Admin yang approve
	ApprovedAt *string `gorm:"type:datetime" json:"approvedAt"`                    // Waktu approval
	Notes      string  `gorm:"type:text" json:"notes"`                             // Catatan admin

	User     User  `gorm:"foreignKey:UserID" json:"user"`                       // Relasi ke User
	Approver *User `gorm:"foreignKey:ApprovedBy;references:ID" json:"approver"` // Relasi ke Admin
}
