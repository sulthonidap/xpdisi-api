package config

type App struct {
	Port string `json:"port" validate:"required"`
}
