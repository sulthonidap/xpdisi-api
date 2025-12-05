package test

import (
	"os"
	"testing"

	"github.com/alicebob/miniredis"
	"github.com/redis/go-redis/v9"
	logrus "github.com/sirupsen/logrus"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"xpdisi.id/api/config"
	"xpdisi.id/api/database"
	log "xpdisi.id/api/log"
)

var testDBConn *gorm.DB
var testRedisConn *redis.Client

func TestMain(m *testing.M) {
	//log.SetFlags(log.LstdFlags | log.Lshortfile)
	log.Logger = logrus.New()
	log.Logger.SetLevel(logrus.InfoLevel)
	log.Logger.SetFormatter(&logrus.JSONFormatter{})

	initDB(testDBConn)
	code := m.Run()
	os.Exit(code)
}

func initDB(db *gorm.DB) (*gorm.DB, error) {
	var err error

	// Load environment variables
	config.Init()
	cfg := config.GetAll()
	// Open new database connection
	DBHOST := cfg.Database.Host
	DBPORT := cfg.Database.Port
	DBUSER := cfg.Database.User
	DBPASS := cfg.Database.Pass
	DBNAME := cfg.Database.Name
	connstring := DBUSER + ":" + DBPASS + "@(" + DBHOST + ":" + DBPORT + ")/" + DBNAME + "?charset=utf8mb4&parseTime=True&loc=UTC"

	db, err = gorm.Open(mysql.Open(connstring), &gorm.Config{
		// Logger: logger.Default.LogMode(logger.Info), // uncomment to debug query
	})
	if err != nil {
		log.Error(err)
		os.Exit(1)
	}

	err = db.Exec("DROP DATABASE etle").Error
	if err != nil {
		log.Error(err)
		os.Exit(1)
	}

	err = db.Exec("CREATE DATABASE etle").Error
	if err != nil {
		log.Error(err)
		os.Exit(1)
	}
	sqlDB, _ := db.DB()
	sqlDB.Close()

	db, err = gorm.Open(mysql.Open(connstring), &gorm.Config{
		// Logger: logger.Default.LogMode(logger.Info), // uncomment to debug query
	})
	if err != nil {
		log.Error(err)
		os.Exit(1)
	}

	// Migration
	database.Migrate(db)

	return db, err
}

func initRedis(redisConn *redis.Client) (*redis.Client, error) {
	mr, err := miniredis.Run()
	if err != nil {
		log.Error("an error " + err.Error() + " was not expected when opening a stub database connection")
		return nil, err
	}

	client := redis.NewClient(&redis.Options{
		Addr: mr.Addr(),
	})
	return client, nil
}

func initSeed(db *gorm.DB) error {
	var err error

	err = db.Exec(`INSERT INTO provinces (id, created_at, updated_at, deleted_at, name) 
	VALUES (1,'2023-10-11 10:00:00', '2023-10-11 10:00:00', NULL, 'DKI Jakarta');`).Error
	if err != nil {
		return err
	}

	err = db.Exec(`INSERT INTO regencies (id, created_at, updated_at, deleted_at, name, province_id)
VALUES (1,'2023-10-11 10:00:00', '2023-10-11 10:00:00', NULL, 'Jakarta Selatan', 1);`).Error
	if err != nil {
		return err
	}

	err = db.Exec(`INSERT INTO mitras (created_at, updated_at, deleted_at, name, address, phone, province_id, regency_id, active, distance_max, price_max, price_courier_max)
VALUES ('2023-10-11 10:00:00', '2023-10-11 10:00:00', NULL, 'Company Name', '123 Main Street', '1234567890', 1, 1, 1, 0, 0, 0);`).Error
	if err != nil {
		return err
	}

	err = db.Exec(`INSERT INTO users (created_at, updated_at, deleted_at, username, fullname, active, coordinator, phone, password, role, mitra_id)
VALUES ('2023-10-11 10:00:00', '2023-10-11 10:00:00', NULL, 'admin@xpdisi.id', 'Xpdisi Admin', 1, 0, '1234567890', '$2a$14$56JmBK5gn6RLKPGBxVyhOOzRs0gk20MnU60Fab4yjlWIhbhwFfDYe', 'user_role', 1);`).Error
	if err != nil {
		return err
	}

	return nil
}

type TokenResponse struct {
	Token string `json:"token"`
}
