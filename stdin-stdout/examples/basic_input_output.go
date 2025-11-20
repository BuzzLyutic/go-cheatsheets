package main

import (
	"fmt"
)

func basicIO() {
	
	// Read one value
	var name string
	fmt.Print("Enter your name: ")
	fmt.Scan(&name) // Reads to the spacebar
	fmt.Println("Hello,", name)
	
	// Read more than one value
	var age int
	var city string
	fmt.Print("Enter age and city: ")
	fmt.Scan(&age, &city)
	fmt.Printf("Age: %d, City: %s\n", age, city)
	
	// Read full string (with spacebars)
	var fullName string
	fmt.Print("Enter your full name: ")
	fmt.Scanln(&fullName) // Reads to \n, but doesn't include spacebars in the middle
	
	
	// Basic formatting
	num := 42
	pi := 3.14159
	isActive := true
	
	fmt.Printf("Integer: %d\n", num)           // Decimal
	fmt.Printf("Hex: %x\n", num)             // Hexadecimal
	fmt.Printf("Binary: %b\n", num)        // Binary
	fmt.Printf("Float: %.2f\n", pi)          // 2 digits after comma
	fmt.Printf("Boolean: %t\n", isActive)    // true/false
	fmt.Printf("String: %s\n", "text")       // String
	fmt.Printf("Quoted: %q\n", "text")       // "text" in quotes
	fmt.Printf("Type: %T\n", pi)             // Variable type
	fmt.Printf("Value: %v\n", struct{X int}{42}) // Universal format
	fmt.Printf("Value+: %+v\n", struct{X int}{42}) // With field's name
	
	// Alignment and width
	fmt.Printf("|%10s|\n", "right")    // Alignment to the right (10 characters)
	fmt.Printf("|%-10s|\n", "left")    // Alignment to the left
	fmt.Printf("|%010d|\n", 42)        // Filling with zeroes
	
	// Sprintf - Formatting strings
	message := fmt.Sprintf("User %s is %d years old", name, age)
	fmt.Println(message)
}
