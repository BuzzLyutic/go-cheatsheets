package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"
)

func efficientWrite() {
	// bufio writer - buffered write
	
	writer := bufio.NewWriter(os.Stdout)
	
	// Write to buffer (doesn't get displayed yet)
	writer.WriteString("This is ")
	writer.WriteString("buffered ")
	writer.WriteString("output!\n")
	
	// Flush - forced buffer displaying
	writer.Flush()
	
	// Efficiency example
	
	fmt.Println("\nPerfomance comparing")
	
	// Without buffer
	start := time.Now()
	for i := 0; i < 10000; i++ {
		fmt.Fprintf(os.Stdout, "Line %d\n", i)
	}
	fmt.Printf("\nWithout buffer: %v\n", time.Since(start))
	
	// With buffer
	start = time.Now()
	bufWriter := bufio.NewWriter(os.Stdout)
	for i := 0; i < 10000; i++ {
		fmt.Fprintf(bufWriter, "Line %d\n", i)
	}
	bufWriter.Flush()
	fmt.Printf("With buffer: %v\n", time.Since(start))
	
	// Different write methods
	
	w := bufio.NewWriter(os.Stdout)
	
	// WriteString - write string)
	w.WriteString("\nWrite methods:\n")
	
	// WriteByte - write one byte
	w.WriteByte('>')
	w.WriteByte(' ')
	
	// WriteRune - write rune (Unicode character)
	w.WriteRune('Я')
	w.WriteRune('\n')
	
	// Write - write byte slice
	data := []byte("Byte data\n")
	w.Write(data)
	
	// Check buffer size
	fmt.Fprintf(w, "Available in the buffer: %d bytes\n", w.Available())
	fmt.Fprintf(w, "Buffered: %d bytes\n", w.Buffered())
	
	// Be sure to call Flush at the end!
	w.Flush()
	
	// Combined example: read and write
	
	fmt.Println("\nCopying with buffer")
	fmt.Println("Enter text (END to stop):")
	
	reader := bufio.NewReader(os.Stdin)
	writer = bufio.NewWriter(os.Stdout)
	
	lineNum := 1
	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			break
		}
		
		line = strings.TrimSpace(line)
		if line == "END" {
			break
		}
		
		// Buffered write
		fmt.Fprintf(writer, "[%d] %s\n", lineNum, line)
		lineNum++
	}
	
	writer.Flush()
}
