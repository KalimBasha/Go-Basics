package main

import (
	"budgeting_app/common"
	"budgeting_app/internal/models"
	"log"
)

func main() {
	db, err := common.MyDB()
	if err != nil {
		panic(err)
	}
	err = db.AutoMigrate(&models.UserModel{})
	if err != nil {
		panic(err)
	}
	log.Println("Migration is completed")
}
