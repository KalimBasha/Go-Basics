package common

import (
	"fmt"
	"log"
	"os"

	"gorm.io/gorm"
	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
)

func MyDB() (*gorm.DB, error) {
	err := godotenv.Load()
	if err != nil {
		panic("Error loading .env file")
	}

	host := os.Getenv("DB_HOST")
	port := os.Getenv("DB_PORT")
	dbName := os.Getenv("DB_DATABASE")
	usn := os.Getenv("DB_USERNAME")
	pwd := os.Getenv("DB_PASSWORD")

	//Database connection as we're using postgres
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable TimeZone=Asia/Shanghai", host, usn, pwd, dbName, port)
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}
	log.Default().Println("Database Connection Succsessful")
	return db, nil

}
