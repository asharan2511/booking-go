package main

import (
	"fmt"
	"sync"
	"time"
)

	var conferenceName = "GO Conference"
	const conferenceTicket = 50
	var remainingTickets uint = 50
	var bookings = []UserData{}


type UserData struct {
	firstName string
	lastName string
	email string
	userTickets uint
}

var wg = sync.WaitGroup{}

func main(){
	
	greet()
	

		//create user
		firstName,lastName,email,userTickets :=createUser()
		//input validations
		isValidName,isValidEmail :=inputValidation(firstName,lastName,email)


		if !isValidName || !isValidEmail {
			fmt.Println("PLease enter valid name and email, firstname and lastname should be atleast 2 character long (each) and the email should be valid email address")
		
		}
		fmt.Printf("The user registerd is: %s %s, with the Email: %s, and wants: %d tickets\n",firstName,lastName,email,userTickets)

		//book tickets
		if remainingTickets==0 {
			fmt.Println("All the tickets are sold GoodBye")
		
		}else{
			bookingTickets(userTickets,firstName,lastName,email)
			wg.Add(1)
			go sendTicket(userTickets,firstName,lastName,email)

		
		}
		

	wg.Wait()
}

func greet() {
	fmt.Printf("Welcome to %s booking application \n",conferenceName)
	fmt.Printf("We have total of %d tickets and %d are still available\n", conferenceTicket,remainingTickets)
	fmt.Println("Get your tickets here to attend")
}

func printFirstNames(bookings []UserData) [] string{
	 firstNames := []string{}

	 	for index:=range bookings {
			firstNames = append(firstNames,bookings[index].firstName)
		}
	 return firstNames
}

func createUser() (string,string,string,uint){

	var firstName string
		var lastName string
		var email string
		var userTickets uint
	fmt.Print(" Enter your first name: ")
		fmt.Scan(&firstName)
		fmt.Print(" Enter your last name: ")
		fmt.Scan(&lastName)
		fmt.Print(" Enter your Email: ")
		fmt.Scan(&email)
		fmt.Print("Enter the number of tickets you want: ")
		fmt.Scan(&userTickets)

		return firstName,lastName,email,userTickets
}


func bookingTickets(userTickets uint,firstName string,lastName string,email string){


		var userData = UserData{
			firstName: firstName,
			lastName: lastName,
			email: email,
			userTickets: userTickets,
		}
		if remainingTickets >=userTickets {
			remainingTickets-=userTickets
			bookings = append(bookings, userData)
			fmt.Printf("%d tickets booked\n",userTickets)
		}else{
			fmt.Printf("The user can book %d tickets at max\n",remainingTickets)
		}
		var firstNames = printFirstNames(bookings)
		fmt.Printf("These are all of our booking: %v \n", firstNames )
}


func sendTicket(userTickets uint,firstName string,lastName string,email string) {
	time.Sleep(10 * time.Second)
	var ticket = fmt.Sprintf("%v tickets for %v %v",userTickets,firstName,lastName)
	fmt.Println("#############")
	fmt.Printf("Sending ticket:\n %v to email address %v\n",ticket,email)
	fmt.Println("#####################")
	wg.Done()
}