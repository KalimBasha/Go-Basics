package helper  //if it belongs to the same main package and no need of importing these functions in main package

import 	(
	"fmt"
	"strconv"
)
	
//Already we're using this function from main package this is the example from another package creation ans uses
func BookTicket(userTickets uint,firstName string,lastName string,email string,remainingTickets uint,bookings []map[string]string,conferenceName string){
	remainingTickets = remainingTickets - userTickets

	var userData = make(map[string]string)
	userData["firstName"] = firstName
	userData["lastName"] = lastName
	userData["email"] = email
	userData["noOfTickets"] = strconv.FormatUint(uint64(userTickets),10) //converting the uint to string

	bookings = append(bookings, userData)

	fmt.Printf("Hii!!! %v your %v tickets for the %v is confirmed. You'll get the confirmation mail for the registered mail %v \n",firstName,userTickets,conferenceName,email)
	fmt.Printf("Remaining tickets after booking is %v \n",remainingTickets)
	fmt.Printf("The List of Bookings are %v\n",bookings)
}


