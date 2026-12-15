package main

import "fmt"

func main() {
	/*
		Variable Declaration
	*/

	// var <name> T = <x>
	var firstName string = "Mochammad"
	// var := <x>
	middleName := "Alif"
	// var <name> T
	var lastName string
	// <name> = <x>
	lastName = "Kurniawan"
	// print firstName, middleName, lastName
	fmt.Printf("Hello, %s %s %s!\n", firstName, middleName, lastName)

	/*
		Multiple Variable Declaration
	*/

	// var <name>, <name>, <name> T
	var one, two, three int
	// <name>, <name>, <name> = <x>, <x>, <x>
	one, two, three = 1, 2, 3
	// print one, two, three
	fmt.Printf("one: %d, two: %d, three: %d\n", one, two, three)

	// var <name>, <name>, <name> T = <x>, <x>, <x>
	var four, five, six int = 4, 5, 6
	// print four, five, six
	fmt.Printf("four: %d, five: %d, six: %d\n", four, five, six)
	// var
	var (
		// <name> = <x>
		seven = 7
		// <name> = <x>
		eight = 8
		// <name> = <x>
		nine = 9
	)
	// print seven, eight, nine
	fmt.Printf("seven: %d, eight: %d, nine: %d\n", seven, eight, nine)
	// <name>, <name>, <name> := <x>, <x>, <x>
	ten, eleven, twelve := 10, 11, 12
	// print ten, eleven, twelve
	fmt.Printf("ten: %d, eleven: %d, twelve: %d", ten, eleven, twelve)
}
