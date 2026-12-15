package main

import "fmt"

func main() {
	// Constant Declaration
	const PHI float32 = 3.14
	fmt.Println("PHI:", PHI)

	// Multiple Constant Declaration
	const (
		// Declaration Without Types
		square   = "kotak"
		floatNum = 2.2
		// Declaration With Types
		isToday bool  = true
		numeric uint8 = 1
	)

	// print output
	fmt.Println("square:", square)
	fmt.Println("floatNum:", floatNum)
	fmt.Println("isToday:", isToday)
	fmt.Println("numeric:", numeric)

}
