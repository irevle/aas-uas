package models

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/joho/godotenv"
)

var Db *sql.DB
func ConnectDb(){
	err := godotenv.Load()
	if err != nil {
		log.Println("Error ConnectDb : .env gak bisa dibaca")
	}

	connStr := fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=disable",
		os.Getenv("DB_USER"),
		os.Getenv("DB_PSWD"),
		os.Getenv("DB_HOST"),
		os.Getenv("DB_PORT"),
		os.Getenv("DB_NAME"),
	)

	Db, err = sql.Open("pgx", connStr)
	if err != nil{
		log.Fatal("Error ConnectDb: gagal connect db")
	}
	defer Db.Close()

	err = Db.Ping()
	if err != nil {
		log.Fatalln("Error ConnectDb: gagal ping db")
	}

	fmt.Println("Conected!")
}