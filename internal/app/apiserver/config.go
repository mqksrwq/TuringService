package apiserver

import "os"

type Config struct {
	Address string
}

func NewConfig() *Config {
	addr := os.Getenv("API_ADDRESS")
	if addr == "" {
		addr = ":8080"
	}

	return &Config{
		Address: addr,
	}
}
