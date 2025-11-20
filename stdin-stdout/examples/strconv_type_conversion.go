package main

import (
	"fmt"
	"strconv"
)

func typeConversion() {
	// string → int
	
	// Atoi (ASCII to Integer) - the easiest way
	str1 := "42"
	num1, err := strconv.Atoi(str1)
	if err != nil {
		fmt.Printf("Convertation error: %v\n", err)
	}
	fmt.Printf("'%s' → %d (Type: %T)\n", str1, num1, num1)
	
	// ParseInt - for different number systems and sizes
	str2 := "101010" // Binary 42
	num2, err := strconv.ParseInt(str2, 2, 64) // base=2 (binary), bitSize=64
	if err != nil {
		fmt.Printf("Error: %v\n", err)
	}
	fmt.Printf("Binary '%s' → %d\n", str2, num2)
	
	str3 := "2A" // Hex 42
	num3, err := strconv.ParseInt(str3, 16, 64) // base=16 (hex)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
	}
	fmt.Printf("Hex '%s' → %d\n", str3, num3)
	
	// ParseInt с base=0 - automatic detection (0x for hex, 0 for octal)
	num4, _ := strconv.ParseInt("0x2A", 0, 64)
	fmt.Printf("Auto-detect '0x2A' → %d\n", num4)
	
	// ParseUint - for unsigned numbers
	unum, err := strconv.ParseUint("255", 10, 8)
	fmt.Printf("Unsigned: %d (тип: uint8)\n", uint8(unum))
	
	// string → float
	
	floatStr := "3.14159"
	floatNum, err := strconv.ParseFloat(floatStr, 64) // bitSize=64 for float64
	if err != nil {
		fmt.Printf("Error: %v\n", err)
	}
	fmt.Printf("'%s' → %.5f\n", floatStr, floatNum)
	
	// Scientific notation
	sciStr := "1.23e-4"
	sciNum, _ := strconv.ParseFloat(sciStr, 64)
	fmt.Printf("'%s' → %f\n", sciStr, sciNum)
	
	// string → bool
	
	boolStr := "true"
	boolVal, err := strconv.ParseBool(boolStr)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
	}
	fmt.Printf("'%s' → %t\n", boolStr, boolVal)
	
	// ParseBool takes: 1, t, T, TRUE, true, True, 0, f, F, FALSE, false, False
	testValues := []string{"1", "0", "T", "F", "yes"} // yes will trigger error
	for _, v := range testValues {
		if b, err := strconv.ParseBool(v); err == nil {
			fmt.Printf("'%s' → %t\n", v, b)
		} else {
			fmt.Printf("'%s' → ERROR: %v\n", v, err)
		}
	}
	
	// int → string
	
	// Itoa (Integer to ASCII) - the easiest way
	numToConvert := 42
	result1 := strconv.Itoa(numToConvert)
	fmt.Printf("%d → '%s'\n", numToConvert, result1)
	
	// FormatInt - choose the number system
	result2 := strconv.FormatInt(42, 2)  // Binary
	result3 := strconv.FormatInt(42, 16) // Hex
	result4 := strconv.FormatInt(42, 8)  // Octal
	fmt.Printf("42 → binary: %s, hex: %s, octal: %s\n", result2, result3, result4)
	
	// FormatUint - for unsigned
	var unsigned uint64 = 255
	resultU := strconv.FormatUint(unsigned, 10)
	fmt.Printf("uint %d → '%s'\n", unsigned, resultU)
	
	// float → string
	
	pi := 3.14159265359
	
	// FormatFloat(number, format, accuracy, size)
	// Format: 'f' (123.456), 'e' (1.23e+02), 'g' (auto)
	
	resultF1 := strconv.FormatFloat(pi, 'f', 2, 64) // 2 digits after comma
	resultF2 := strconv.FormatFloat(pi, 'e', 3, 64) // Scientific notation
	resultF3 := strconv.FormatFloat(pi, 'g', -1, 64) // Auto, max accuracy
	
	fmt.Printf("%.10f → 'f,2': %s\n", pi, resultF1)
	fmt.Printf("%.10f → 'e,3': %s\n", pi, resultF2)
	fmt.Printf("%.10f → 'g,-1': %s\n", pi, resultF3)
	
	// bool → string
	
	boolValue := true
	resultB := strconv.FormatBool(boolValue)
	fmt.Printf("%t → '%s'\n", boolValue, resultB)
	
	// Error handling
	
	fmt.Println("\nError handling")
	
	invalidInputs := []string{"abc", "12.34.56", "999999999999999999999", ""}
	
	for _, input := range invalidInputs {
		if num, err := strconv.Atoi(input); err != nil {
			// Check error's type
			if numError, ok := err.(*strconv.NumError); ok {
				fmt.Printf("Input: '%s'\n", input)
				fmt.Printf("  Func: %s\n", numError.Func)
				fmt.Printf("  Num: %s\n", numError.Num)
				fmt.Printf("  Err: %v\n", numError.Err)
			}
		} else {
			fmt.Printf("'%s' → %d (success)\n", input, num)
		}
	}
}
