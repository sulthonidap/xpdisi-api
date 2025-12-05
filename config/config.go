package config

import (
	"flag"
	"os"

	log "xpdisi.id/api/log"

	"github.com/go-playground/validator/v10"
	"github.com/joho/godotenv"
)

type Config struct {
	App                  App
	Database             Database
	Jwt                  Jwt
	Whatsapp             Whatsapp
	Vroom                Vroom
	RedisURL             string
	OTLPServiceName      string
	OTLPExporterEndpoint string
}

// Init loads environment variables
func Init() (*Config, error) {
	mode := os.Getenv("GIN_MODE")

	envFile := ".env.development"
	if mode == "release" {
		envFile = ".env.production"
	}

	if flag.Lookup("test.v") != nil {
		envFile = "../" + envFile
	}

	err := godotenv.Load(envFile)
	if err != nil {
		log.Info("Warning: failed to load " + envFile + " file. Will use existing env var if any.")
	}

	cfg := &Config{
		App: App{
			Port: os.Getenv("APPPORT"),
		},
		Database: Database{
			Host: os.Getenv("DBHOST"),
			Port: os.Getenv("DBPORT"),
			User: os.Getenv("DBUSER"),
			Pass: os.Getenv("DBPASS"),
			Name: os.Getenv("DBNAME"),
		},
		Jwt: Jwt{
			Secret: os.Getenv("JWT_SECRET"),
		},
		RedisURL:             os.Getenv("REDIS_URL"),
		OTLPServiceName:      os.Getenv("SERVICE_NAME"),
		OTLPExporterEndpoint: os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT"),
	}

	validate := validator.New()
	err = validate.Struct(cfg)
	if err != nil {
		return nil, err
	}

	return cfg, nil
}

func GetAll() *Config {
	return &Config{
		App: App{
			Port: os.Getenv("APPPORT"),
		},
		Database: Database{
			Host: os.Getenv("DBHOST"),
			Port: os.Getenv("DBPORT"),
			User: os.Getenv("DBUSER"),
			Pass: os.Getenv("DBPASS"),
			Name: os.Getenv("DBNAME"),
		},
		Jwt: Jwt{
			Secret: os.Getenv("JWT_SECRET"),
		},
		Whatsapp: Whatsapp{
			WaUrl:      os.Getenv("WA_GW_URL"),
			WaSender:   os.Getenv("WA_GW_SENDER"),
			WaUsername: os.Getenv("WA_GW_USERNAME"),
			WaPassword: os.Getenv("WA_GW_PASSWORD"),
		},
		OTLPServiceName:      os.Getenv("SERVICE_NAME"),
		OTLPExporterEndpoint: os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT"),
		Vroom: Vroom{
			VroomUrl: os.Getenv("VROOM_URL"),
		},
	}
}
