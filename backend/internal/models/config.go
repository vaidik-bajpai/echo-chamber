package models

type Config struct {
	Env  string `json:"environment" validate:"oneof=development staging production"`
	Host string `json:"host" validate:"-"`
	Port int    `json:"port" validate:"gte=1024,lte=65535"`
}
