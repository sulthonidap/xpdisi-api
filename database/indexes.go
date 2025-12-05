package database

import "gorm.io/gorm"

// AddIndexes - menambahkan index tambahan untuk optimasi performa
func AddIndexes(db *gorm.DB) error {
	// Index untuk tabel Order
	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_orders_status ON orders(status)").Error; err != nil {
		return err
	}

	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_orders_refno ON orders(ref_no)").Error; err != nil {
		return err
	}

	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_orders_phone ON orders(phone)").Error; err != nil {
		return err
	}

	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_orders_ispaid ON orders(is_paid)").Error; err != nil {
		return err
	}

	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_orders_payment_date ON orders(payment_date)").Error; err != nil {
		return err
	}

	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_orders_created_at ON orders(created_at)").Error; err != nil {
		return err
	}

	// Composite index untuk query yang sering digunakan
	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_orders_status_mitra ON orders(status, mitra_id)").Error; err != nil {
		return err
	}

	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_orders_status_created ON orders(status, created_at)").Error; err != nil {
		return err
	}

	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_orders_paid_date ON orders(is_paid, payment_date)").Error; err != nil {
		return err
	}

	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_orders_mitra_created ON orders(mitra_id, created_at)").Error; err != nil {
		return err
	}

	// Date fields untuk status-specific queries
	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_orders_preprocess_date ON orders(preprocess_date)").Error; err != nil {
		return err
	}

	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_orders_process_date ON orders(process_date)").Error; err != nil {
		return err
	}

	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_orders_tasked_date ON orders(tasked_date)").Error; err != nil {
		return err
	}

	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_orders_assigned_date ON orders(assigned_date)").Error; err != nil {
		return err
	}

	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_orders_pickup_date ON orders(pickup_date)").Error; err != nil {
		return err
	}

	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_orders_finish_date ON orders(finish_date)").Error; err != nil {
		return err
	}

	// Business logic fields
	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_orders_payment ON orders(payment)").Error; err != nil {
		return err
	}

	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_orders_is_pending ON orders(is_pending)").Error; err != nil {
		return err
	}

	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_orders_sending ON orders(sending)").Error; err != nil {
		return err
	}

	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_orders_is_void ON orders(is_void)").Error; err != nil {
		return err
	}

	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_orders_is_lab ON orders(is_lab)").Error; err != nil {
		return err
	}

	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_orders_updated_at ON orders(updated_at)").Error; err != nil {
		return err
	}

	// Search fields
	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_orders_name ON orders(name)").Error; err != nil {
		return err
	}

	// Additional composite indexes untuk query yang sangat sering digunakan
	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_orders_status_paid ON orders(status, is_paid)").Error; err != nil {
		return err
	}

	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_orders_status_lab ON orders(status, is_lab)").Error; err != nil {
		return err
	}

	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_orders_mitra_status ON orders(mitra_id, status)").Error; err != nil {
		return err
	}

	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_orders_user_status ON orders(user_id, status)").Error; err != nil {
		return err
	}

	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_orders_payment_mitra ON orders(payment, mitra_id)").Error; err != nil {
		return err
	}

	// Index untuk tabel Customer
	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_customers_phone ON customers(phone)").Error; err != nil {
		return err
	}

	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_customers_refno ON customers(ref_no)").Error; err != nil {
		return err
	}

	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_customers_islab ON customers(is_lab)").Error; err != nil {
		return err
	}

	// Index untuk tabel User
	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_users_username ON users(username)").Error; err != nil {
		return err
	}

	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_users_phone ON users(phone)").Error; err != nil {
		return err
	}

	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_users_role ON users(role)").Error; err != nil {
		return err
	}

	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_users_active ON users(active)").Error; err != nil {
		return err
	}

	// Composite index untuk User
	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_users_role_active ON users(role, active)").Error; err != nil {
		return err
	}

	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_users_mitra_active ON users(mitra_id, active)").Error; err != nil {
		return err
	}

	// Index untuk tabel Mitra
	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_mitras_active ON mitras(active)").Error; err != nil {
		return err
	}

	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_mitras_integrator ON mitras(integrator_id)").Error; err != nil {
		return err
	}

	// Composite index untuk Mitra
	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_mitras_integrator_active ON mitras(integrator_id, active)").Error; err != nil {
		return err
	}

	// Index untuk tabel Presence
	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_presences_user_date ON presences(user_id, created_at)").Error; err != nil {
		return err
	}

	// Index untuk tabel Activity (tidak ada user_id, hanya created_at)
	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_activities_created_at ON activities(created_at)").Error; err != nil {
		return err
	}

	return nil
}
