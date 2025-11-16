package main

import (
	"log"
	"os"
	"github.com/joho/godotenv"
	"satuhikmah-backend/cmd"
)

func main() {
	if os.Getenv("ENV") != "production" {
		err := godotenv.Load()
		if err != nil {
			log.Println("⚠️ WARNING: No .env file found (development mode)")
		}
	}

	cmd.StartServer()
}
