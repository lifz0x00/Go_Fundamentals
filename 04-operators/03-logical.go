package main

import "fmt"

func main(){
	var left bool = false
	var right bool = true

	// AND
	var leftAndRight bool = left && right
	fmt.Printf("left && right: %t\n", leftAndRight)

	// OR
	var leftOrRight bool = left || right
	fmt.Printf("left || right: %t\n", leftOrRight)

	// NOT
	var leftReverse bool = !left
	fmt.Printf("!left: %t\n", leftReverse)
}