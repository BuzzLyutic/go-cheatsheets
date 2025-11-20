package main

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"os"
	"strings"
)

func advancedTechniques() {
	// Custom split function for Scanner
	
	fmt.Println("Custom splitter")
	
	// Separate by commas instead of \n
	input := "apple,banana,orange,grape"
	scanner := bufio.NewScanner(strings.NewReader(input))
	
	// Custom separation function
	scanner.Split(func(data []byte, atEOF bool) (advance int, token []byte, err error) {
		// Look for comma
		if i := bytes.IndexByte(data, ','); i >= 0 {
			return i + 1, data[0:i], nil
		}
		
		if atEOF && len(data) > 0 {
			return len(data), data, nil
		}
		return 0, nil, nil
	})
	
	for scanner.Scan() {
		fmt.Printf("Token: %s\n", scanner.Text())
	}
	
	// Work with io.Reader and io.Writer
	
	fmt.Println("\nio.Reader/Writer")
	
	// Create Reader from the string
	reader := strings.NewReader("Hello from io.Reader!")
	
	// Create Writer into buffer
	var buffer bytes.Buffer
	writer := bufio.NewWriter(&buffer)
	
	written, _ := io.Copy(writer, reader)
	writer.Flush()
	
	fmt.Printf("Bytes copied: %d\n", written)
	fmt.Printf("Result: %s\n", buffer.String())
	
	// Read fixed number of bytes
	
	fmt.Println("\nFixed size read")
	
	data := "1234567890ABCDEF"
	r := bufio.NewReader(strings.NewReader(data))
	
	// Read 5 bytes
	chunk := make([]byte, 5)
	for {
		n, err := r.Read(chunk)
		if n > 0 {
			fmt.Printf("%d bytes read: %s\n", n, chunk[:n])
		}
		if err == io.EOF {
			break
		}
	}
	
	// Peek - view without extraction
	
	fmt.Println("\nPeek")
	
	r = bufio.NewReader(strings.NewReader("Preview this!"))
	
	// View first 7 bytes without extraction
	peeked, _ := r.Peek(7)
	fmt.Printf("Peek: %s\n", peeked)
	
	// Read all - peek didn't change the position
	all, _ := io.ReadAll(r)
	fmt.Printf("ReadAll: %s\n", all)
	
	// Multi-line unput with a terminator
	
	fmt.Println("Enter text (END in a separate line to stop):")
	
	var multiline strings.Builder
	scanner = bufio.NewScanner(os.Stdin)
	
	for scanner.Scan() {
		line := scanner.Text()
		if line == "END" {
			break
		}
		multiline.WriteString(line)
		multiline.WriteString("\n")
	}
	
	fmt.Printf("\nYou entered (%d characters):\n%s\n", 
		multiline.Len(), multiline.String())
	
	// Buffered output into different threads simultaniously
	
	fmt.Println("MultiWriter")
	
	// Output into stdout and buffer at the same time
	var logBuffer bytes.Buffer
	multiWriter := io.MultiWriter(os.Stdout, &logBuffer)
	
	fmt.Fprintf(multiWriter, "It is written in 2 places!\n")
	fmt.Fprintf(multiWriter, "Line 2\n")
	
	fmt.Printf("\nSaved into buffer:\n%s", logBuffer.String())
	
	// Efficient big files processing 
	
	demonstrateLargeDataProcessing()
}

// demonstrateLargeDataProcessing - simulation of processing big files
func demonstrateLargeDataProcessing() {
	fmt.Println("\nBig data processing")
	
	// Simulate a big data stream
	largeData := strings.Repeat("Line of data\n", 1000)
	reader := bufio.NewReaderSize(strings.NewReader(largeData), 8192)
	writer := bufio.NewWriterSize(os.Stdout, 8192)
	
	defer writer.Flush()
	
	lineCount := 0
	byteCount := 0
	
	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			if err != io.EOF {
				fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			}
			break
		}
		
		lineCount++
		byteCount += len(line)
		
		// Process each 100-th line
		if lineCount%100 == 0 {
			fmt.Fprintf(writer, "[%d lines processed, %d bytes]\n", 
				lineCount, byteCount)
		}
	}
	
	fmt.Fprintf(writer, "Result: %d lines, %d bytes\n", lineCount, byteCount)
}
