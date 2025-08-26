package main //if it belongs to the same main package and no need of importing these functions in main package

import (
	// "fmt"
	"strings"
)

func validateUserInputs(firstName string, lastName string,email string, userTickets uint, remainingTickets uint)(bool,bool,bool){
	isValidName := len(firstName)>1 && len(lastName)>1
	isValidEmail := strings.Contains(email,"@") //contains is used to check whether the given value is present in that variable or not
	isValidTicket := userTickets>0 && userTickets <= remainingTickets
	return isValidName,isValidEmail,isValidTicket
}

func printFirstName() []string {  //outer []string is to define the datatype of returning values have to define explicitly
	firstNames := []string{}  // declaring slice
	for _,booking := range bookings{  //when we're not using something we can give underscore(_) there
		// var names = strings.Fields(booking) //to split the names and stored in the form of splice
		// firstNames = append(firstNames, booking["firstName"])
		firstNames = append(firstNames, booking.firstName)
	}
	return firstNames
}



/* To run multiple files in go

go run file1.go file2.go
	or
go run . (.)specifies to run all files in the specified folder */