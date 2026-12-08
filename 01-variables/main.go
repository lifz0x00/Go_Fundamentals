package main

import "fmt"

func main(){
	// var x <T> = value
	var firstName string = "John"

	// var x <T>
	var lastName string
	lastName = "Wick"

	jobTitle := "Assasin"
	fmt.Printf("Hello %s %s\n", firstName, lastName)
	fmt.Println("Job Title:", jobTitle)
}