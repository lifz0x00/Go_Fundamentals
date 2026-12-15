package main

import "fmt"

func main() {
	// integer Types
	var positiveNumber uint8 = 255
	var negativeNumber int8 = -128
	fmt.Printf("positiveNumber: %d\n", positiveNumber)
	fmt.Printf("negativeNumber: %d\n", negativeNumber)

	// float Types
	var floatNumber float32 = 32.32
	fmt.Printf("floatNumber: %.2f\n", floatNumber)

	// bool Types
	var exist bool = true
	fmt.Printf("Exist? %t\n", exist)

	// string Types
	var message string = "Hello"
	fmt.Println(message)
}
