package main //package declaration
import (
	"fmt"
	"sync"
	// "booking-app/helper"
	"strconv"
	// "strings"
	"time"
	"sync"
) //importing packages as a collection using paranthesis

//Package level Variables
//won't be available to other packages
const conferenceTickets uint= 500
var ConferenceName string= "Go Language Conference" //here the datatype is optional
// name := "Basha" //another syntax for declaring and assigning variable in a single line and is used only for variables and not constants
// fmt.Println(name)	
var remainingTickets uint= 500
// var bookings = make([]map[string]string, 0) //we're initialising a list of slices
var bookings = make([]User,0)
type User struct{
	firstName string
	lastName string
	conferenceName string
	noOfTickets uint
}

var wg = sync.WaitGroup{}

func main(){  //function
	// greetUsers(conferenceName,conferenceTickets,remainingTickets) //when we're declaring the variables inside function scope we have to pass it to those functions
	greetUsers() //here no need of passing those variables as we declared the variables outside main function(package level scope)

	for{
		firstName,lastName,email,userTickets := getUserInputs()

		fmt.Println(firstName) //this gives actual value
		fmt.Println(&firstName)  //this gives variable address(pointer->&)

		
		isValidName,isValidEmail,isValidTicket := validateUserInputs(firstName,lastName,email,uint(userTickets),uint(remainingTickets))

		if isValidName && isValidTicket && isValidEmail{
			//function call to book tickets
			BookTicket(userTickets,firstName,lastName,email)

			wg.Add(1) //how many functions are executing we have to indicate inside add function
			go sendTicket(userTickets,firstName,lastName,email) //to execute concurrently

			//call function to print first names
			fmt.Printf("The first names of bookings are: %v\n",printFirstName())

			if remainingTickets == 0{
				fmt.Printf("Our %v tickets sold out. Come back Next Year!!!\n",ConferenceName)
				break //to stop the iterations
			}
		}else{
			if !isValidName{
				fmt.Println("Your Name must be greater than 2 characters")
			}
			if !isValidEmail{
				fmt.Println("Your email is not valid")
			}
			if !isValidTicket{
				fmt.Println("Check once the number of tickets you've booked!!!")
			}
		}
		wg.Wait() //to see how waitgroup is working, remove the for loop from this function and run the program run without wg and with wg to see the difference

	}

}


func greetUsers(){
	fmt.Printf("Welcome to %v Ticket Booking Application\n",ConferenceName) 
	fmt.Printf("Total tickets for %v is %v Available Tickets are:%v \n",ConferenceName,conferenceTickets,remainingTickets)
	fmt.Println("Get your Tickets Here to Attend", ConferenceName) 
}

func getUserInputs()(string,string,string,uint){
	var firstName string //declaring variables
	var lastName string
	var email string
	var userTickets uint
	
	// userName = "kalim"
	// userTickets = 10
	fmt.Println("Enter your firstName :")
	fmt.Scan(&firstName) //Scan is to get the input dynamically
	fmt.Println("Enter your lastName :")
	fmt.Scan(&lastName) 
	fmt.Println("Enter your Email :")
	fmt.Scan(&email)
	fmt.Println("Enter no of Tickets :")
	fmt.Scan(&userTickets)

	return firstName,lastName,email,userTickets

}


func BookTicket(userTickets uint,firstName string,lastName string,email string){
	remainingTickets = remainingTickets - userTickets

	var users = User{
		firstName :firstName,
		lastName: lastName,
		conferenceName: ConferenceName,
		noOfTickets: userTickets,
	}

	var userData = make(map[string]string)
	userData["firstName"] = firstName
	userData["lastName"] = lastName
	userData["email"] = email
	userData["noOfTickets"] = strconv.FormatUint(uint64(userTickets),10) //converting the uint to string

	bookings = append(bookings, users)

	fmt.Printf("Hii!!! %v your %v tickets for the %v is confirmed. You'll get the confirmation mail for the registered mail %v \n",firstName,userTickets,ConferenceName,email)
	fmt.Printf("Remaining tickets after booking is %v \n",remainingTickets)
	fmt.Printf("The List of Bookings are %v\n",bookings)
}

func sendTicket(userTickets uint,firstName string,lastName string,email string){
	time.Sleep(10 * time.Second) //however booking tickets takes time assume 10 seconds so that
	var ticket = fmt.Sprintf("%v tickets for %v %v",userTickets,firstName,lastName) //Sprintf is used to strore the formatting string instead of printing it in console
	fmt.Printf("Sending Ticket :\n %v \nto email address %v\n",ticket,email)
	wg.Done()
}




//printf for formatting we can give any placeholder starts with %(see documentation for values used with this) and have to give the variable after the sentence
//println for printing in new line
//fmt.Println("Total tickets for",ConferenceName,"is",conferenceTickets,"Available Tickets for are:",remainingTickets)
//here order is important
// fmt.Printf("Total tickets for %v is %v Available Tickets are:%v \n",conferenceName,conferenceTickets,remainingTickets)
// fmt.Printf("Total Tickets is %T and Available Tickets are %T\n",conferenceTickets,remainingTickets)
