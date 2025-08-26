package handlers

import "gorm.io/gorm"

type Handler struct {
	DB *gorm.DB
} // it has to accept the db instance 