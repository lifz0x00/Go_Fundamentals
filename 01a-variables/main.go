package main

import "fmt"

func main() {
	// var <var_name> T = value
	var firstName string = "John"

	// var <var_name> T
	var lastName string
	lastName = "Wick"

	jobTitle := "Assasin"
	fmt.Printf("Hello %s %s\n", firstName, lastName)
	fmt.Println("Job Title:", jobTitle)
}
