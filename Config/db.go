package config

import (
	"database/sql"
	"log"
	"os"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

var (
	Database *sql.DB
)

func DBLoader(fileName string) {
	defer func() {
		if r := recover(); r != nil {
			log.Println("Panic On DB Connection %s", r)
		}
	}()
	err := godotenv.Load(fileName)
	if err != nil {
		log.Println("Env Not Found")
	}
	connStr := os.ExpandEnv("host=${DB_HOST} port=${DB_PORT} user=${DB_USER} password=${DB_PASSWORD} dbname=${DB_NAME} sslmode=${DB_SSLMODE}")
	Database, err = sql.Open("postgres", connStr)
	if err != nil {
		log.Println("Error Open Connection")
	}
	if err := Database.Ping(); err != nil {
		log.Println("Failed To Connect To DB ", err)
	}

}
