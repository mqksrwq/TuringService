package main

import (
	"log"

	"github.com/joho/godotenv"
	"github.com/mqksrwq/TuringService/internal/app/apiserver"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Fatal("Error loading .env file")
	}

	config := apiserver.NewConfig()

	if err := apiserver.Start(config); err != nil {
		log.Fatal(err)
	}
}
