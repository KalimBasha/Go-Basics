package models

import "gorm.io/gorm"

type UserModel struct {
	gorm.Model // it is like a pre-built model with some basic fields like created and updated at fields
	FirstName *string // we're using pointer here to accept the null values also if pointer is not there it won't accept null values
	LastName  *string `gorm:"type:varchar(200)"` // also we can mention constraints or datatypes 
	Gender    *string
	Email     string `gorm:"type:varchar(200);not null;unique"`
	Password  string `gorm:"type:varchar(200);not null"`
}

func (receiver UserModel)TableName() string{
	return "users"
} // the function is used to define a custom table name for the defined model here we given as "users"