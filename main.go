package main

import (
	"context"
	"os"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"xpdisi.id/api/config"
	"xpdisi.id/api/database"
	log "xpdisi.id/api/log"
	"xpdisi.id/api/routes"

	"github.com/redis/go-redis/v9"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"

	logrus "github.com/sirupsen/logrus"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

var (
	redisConn *redis.Client
)

func initTracerAuto(collectorURL string, serviceName string) func(context.Context) error {
	log.Info("Initializing APM tracer against OTLP exporter/collector: " + collectorURL)

	var secureOption otlptracehttp.Option
	secureOption = otlptracehttp.WithInsecure()

	exporter, err := otlptracehttp.New(
		context.Background(),
		secureOption,
		otlptracehttp.Option(
			otlptracehttp.WithEndpoint(collectorURL),
		),
	)
	if err != nil {
		log.Error(err)
		// Surpress. If fail, don't use tracer at all
		return nil
	}
	resources, err := resource.New(
		context.Background(),
		resource.WithAttributes(
			attribute.String("service.name", serviceName),
			attribute.String("library.language", "go"),
		),
	)
	if err != nil {
		log.Error(err)
		// Surpress. If fail, don't use tracer at all
		return nil
	}

	otel.SetTracerProvider(
		sdktrace.NewTracerProvider(
			sdktrace.WithSampler(sdktrace.AlwaysSample()),
			sdktrace.WithBatcher(exporter),
			sdktrace.WithResource(resources),
		),
	)
	return exporter.Shutdown
}

func init() {

	log.Logger = logrus.New()
	log.Logger.SetLevel(logrus.InfoLevel)
	log.Logger.SetFormatter(&logrus.JSONFormatter{})

	var err error

	// Load environment variables
	cfg, err := config.Init()
	if err != nil {
		log.Error(err)
		panic(err)
	}

	// Open new database connection
	DBHOST := cfg.Database.Host
	DBPORT := cfg.Database.Port
	DBUSER := cfg.Database.User
	DBPASS := cfg.Database.Pass
	DBNAME := cfg.Database.Name

	connstring := DBUSER + ":" + DBPASS + "@(" + DBHOST + ":" + DBPORT + ")/" + DBNAME + "?charset=utf8mb4&parseTime=True"
	database.DBConn, err = gorm.Open(mysql.Open(connstring), &gorm.Config{
		// Logger: logger.Default.LogMode(logger.Info), // uncomment to debug query
	})
	if err != nil {
		log.Error(err)
		panic("Failed to connect to the database")
	}

	// Configure connection pool
	sqlDB, err := database.DBConn.DB()
	if err != nil {
		log.Error(err)
		panic("Failed to get underlying sql.DB")
	}

	// Set connection pool settings
	sqlDB.SetMaxOpenConns(50)           // Maximum number of open connections
	sqlDB.SetMaxIdleConns(25)           // Maximum number of idle connections
	sqlDB.SetConnMaxLifetime(time.Hour) // Maximum lifetime of a connection

	database.Migrate(database.DBConn)

	if os.Getenv("MIGRATE") == "true" {
		os.Exit(0)
	}

	// Connect to redis
	redisConn = redis.NewClient(&redis.Options{
		Addr:     cfg.RedisURL,
		Password: "", // no password set
		DB:       0,  // use default DB
	})

}

func main() {
	cfg := config.GetAll()

	cleanup := initTracerAuto(cfg.OTLPExporterEndpoint, cfg.OTLPServiceName)
	defer cleanup(context.Background())

	router := routes.SetupRouter(redisConn, database.DBConn)
	router.Run(":" + cfg.App.Port)
}
