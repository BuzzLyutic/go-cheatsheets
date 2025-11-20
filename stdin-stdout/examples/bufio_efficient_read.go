package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func efficientRead() {
	// bufio scanner - for reading line by line
	
	scanner := bufio.NewScanner(os.Stdin)
	
	// Set buffer's size (default - 64KB)
	const maxCapacity = 1024 * 1024 // 1MB
	buf := make([]byte, maxCapacity)
	scanner.Buffer(buf, maxCapacity)
	
	fmt.Println("Enter text (empty line for output):")
	
	// Read line by line
	lineNumber := 1
	for scanner.Scan() {
		line := scanner.Text() // Get string (without \n)
		
		if line == "" {
			break
		}
		
		fmt.Printf("Line %d: %s (length: %d)\n", lineNumber, line, len(line))
		lineNumber++
	}
	
	// Check scanner's errors
	if err := scanner.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "Read error: %v\n", err)
	}
	
	// bufio scanner - read words 
	
	fmt.Println("\nEnter sentence:")
	scanner = bufio.NewScanner(os.Stdin)
	scanner.Scan()
	sentence := scanner.Text()
	
	// Create new scanner to separate sentence by words
	wordScanner := bufio.NewScanner(strings.NewReader(sentence))
	wordScanner.Split(bufio.ScanWords) // Separation by words
	
	words := []string{}
	for wordScanner.Scan() {
		words = append(words, wordScanner.Text())
	}
	
	fmt.Printf("Words found: %d\n", len(words))
	fmt.Printf("Words: %v\n", words)
	
	// bufio reader - for more agile reading
	
	reader := bufio.NewReader(os.Stdin)
	
	fmt.Print("\nEnter string with spacebars: ")
	// ReadString reads to delimiter (including it)
	input, err := reader.ReadString('\n')
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return
	}
	
	// Remove \n and spacebars at the ends
	input = strings.TrimSpace(input)
	fmt.Printf("You entered: '%s'\n", input)
	
	// ReadLine - reads line without \n (low-level)
	fmt.Print("Enter another line: ")
	lineBytes, isPrefix, err := reader.ReadLine()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return
	}
	
	if isPrefix {
		fmt.Println("Warning: the string is too long!")
	}
	
	fmt.Printf("Bytes read: %d\n", len(lineBytes))
	fmt.Printf("Text: %s\n", string(lineBytes))
}
