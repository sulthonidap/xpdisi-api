package config

type Jwt struct {
	Secret string `json:"secret" validate:"required"`
}
