package database

import "gorm.io/gorm"

// Migrate - migrate databases
func Migrate(db *gorm.DB) {
	db.AutoMigrate(&User{})
	db.AutoMigrate(&Activity{})
	db.AutoMigrate(&Province{})
	db.AutoMigrate(&Regency{})
	db.AutoMigrate(&District{})
	db.AutoMigrate(&Village{})
	db.AutoMigrate(&Integrator{})
	db.AutoMigrate(&Mitra{})
	db.AutoMigrate(&Product{})
	db.AutoMigrate(&MitraProduct{})
	db.AutoMigrate(&Order{})
	db.AutoMigrate(&MitraProvince{})
	db.AutoMigrate(&MitraRegency{})
	db.AutoMigrate(&MitraDistrict{})
	db.AutoMigrate(&MitraVillage{})
	db.AutoMigrate(&Customer{})
	db.AutoMigrate(&MitraSchedule{})
	db.AutoMigrate(&CustomerAddress{})
	db.AutoMigrate(&CourierMitra{})
	db.AutoMigrate(&MitraTier{})
	db.AutoMigrate(&Presence{})
	db.AutoMigrate(&OrderFeedback{})
	db.AutoMigrate(&MitraTarget{})
	db.AutoMigrate(&CcoTarget{})
	db.AutoMigrate(&MitraPayrollConfig{})
	db.AutoMigrate(&CcoPayrollRange{})
	db.AutoMigrate(&CcoPayrollDaily{})
	db.AutoMigrate(&LeaveRequest{})
	db.AutoMigrate(&OvertimeRequest{})
	db.AutoMigrate(&LeaveBalance{})
	db.AutoMigrate(&MitraFarmasi{})
	db.AutoMigrate(&MitraFarmasiPoli{})
	db.AutoMigrate(&CourierPresence{})
	db.AutoMigrate(&CourierLocation{})
	db.AutoMigrate(&SensorData{})
	db.AutoMigrate(&RoutePlan{})
	db.AutoMigrate(&RoutePlanItem{})
	db.AutoMigrate(&RouteProgress{})

	// Add performance indexes
	AddIndexes(db)
}
