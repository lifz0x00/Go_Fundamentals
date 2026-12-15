package main

import "fmt"

func main(){
	// constant declaration
	const PHI float32 = 3.14
	fmt.Println("PHI:", PHI)

	// multiple constant declaration
	const (
		square = "kotak"
		isToday bool = true
		numeric uint8 = 1
		floatNum = 2.2
	)

	// print output
	fmt.Println("square:", square)
	fmt.Println("isToday:", isToday)
	fmt.Println("numeric:", numeric)
	fmt.Println("floatNum:", floatNum)
}