package apiserver

import "os"

type Config struct {
	Address string
}

func NewConfig() *Config {
	return &Config{
		Address: os.Getenv("API_ADDRESS"),
	}
}
