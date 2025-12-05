package config

type Database struct {
	Host string `json:"host" validate:"required"`
	Port string `json:"port" validate:"required"`
	User string `json:"user" validate:"required"`
	Pass string `json:"pass"`
	Name string `json:"name" validate:"required"`
}
