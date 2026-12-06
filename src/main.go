package main

import (
	"log"
	"os"

	"github.com/joho/godotenv"

	"aas-uas/src/backend"
	"aas-uas/src/backend/models"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("warning: .env tidak ditemukan, memakai environment sistem")
	}
	for _, k := range []string{"DB_USER", "DB_PSWD", "DB_HOST", "DB_PORT", "DB_NAME", "JWT_SECRET"} {
		if os.Getenv(k) == "" {
			log.Fatalf("environment %s belum di-set", k)
		}
	}

	models.ConnectDb()
	port := os.Getenv("HTTP_PORT")
	backend.Broadcast(port)
}
