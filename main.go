package main

import (
	"log"
	"github.com/joho/godotenv"
	"satuhikmah-backend/cmd"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Println("⚠️ WARNING: No .env file found")
	}

	cmd.StartServer()
}
