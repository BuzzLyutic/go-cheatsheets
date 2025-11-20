package main

import (
	"bytes"
	"fmt"
	"strings"
	"unicode"
)

func stringsManipulation() {
	// STRINGS BUILDER - efficient way to build strings

	// DONT DO THAT (unefficiently):
	// result := ""
	// for i := 0; i < 1000; i++ {
	//     result += strconv.Itoa(i) // Will create a new string each iteration!
	// }

	// DO THIS:
	var builder strings.Builder

	// Pre-allocation of memory (if we know the approximate size)
	builder.Grow(100) // Reserve 100 bytes

	builder.WriteString("Hello")
	builder.WriteString(", ")
	builder.WriteString("World")
	builder.WriteByte('!')
	builder.WriteRune('🚀')

	result := builder.String()
	fmt.Printf("Builder result: %s\n", result)
	fmt.Printf("Builder len: %d, cap: %d\n", builder.Len(), builder.Cap())

	// Reset for re-use
	builder.Reset()

	// strings - work with strings

	text := "  Hello, Go World!  "

	// Trim spaces
	fmt.Printf("Trim: '%s'\n", strings.TrimSpace(text))
	fmt.Printf("TrimLeft: '%s'\n", strings.TrimLeft(text, " "))
	fmt.Printf("TrimRight: '%s'\n", strings.TrimRight(text, " "))
	fmt.Printf("Trim chars: '%s'\n", strings.Trim("!!!Hello!!!", "!"))

	// Search and check
	fmt.Printf("Contains 'Go': %t\n", strings.Contains(text, "Go"))
	fmt.Printf("HasPrefix '  Hello': %t\n", strings.HasPrefix(text, "  Hello"))
	fmt.Printf("HasSuffix '!  ': %t\n", strings.HasSuffix(text, "!  "))
	fmt.Printf("Index of 'Go': %d\n", strings.Index(text, "Go"))
	fmt.Printf("LastIndex of 'o': %d\n", strings.LastIndex(text, "o"))
	fmt.Printf("Count 'l': %d\n", strings.Count(text, "l"))

	// Replace
	fmt.Printf("Replace first 'o': %s\n", strings.Replace(text, "o", "0", 1))
	fmt.Printf("Replace all 'o': %s\n", strings.ReplaceAll(text, "o", "0"))

	// Separation and combination
	csv := "apple,banana,orange,grape"
	fruits := strings.Split(csv, ",")
	fmt.Printf("Split: %v\n", fruits)

	joined := strings.Join(fruits, " | ")
	fmt.Printf("Join: %s\n", joined)

	// SplitN - limit number of divisions
	limited := strings.SplitN(csv, ",", 2)
	fmt.Printf("SplitN(2): %v\n", limited)

	// Fields - separation by spaces
	sentence := "Go  is    awesome" // Different number of spaces
	words := strings.Fields(sentence)
	fmt.Printf("Fields: %v\n", words)

	fmt.Printf("ToUpper: %s\n", strings.ToUpper("hello"))
	fmt.Printf("ToLower: %s\n", strings.ToLower("WORLD"))
	fmt.Printf("Repeat: %s\n", strings.Repeat("Go", 3))

	// Compare
	fmt.Printf("Compare 'abc' vs 'abc': %d\n", strings.Compare("abc", "abc")) // 0
	fmt.Printf("Compare 'abc' vs 'xyz': %d\n", strings.Compare("abc", "xyz")) // -1
	fmt.Printf("EqualFold 'Go' vs 'go': %t\n", strings.EqualFold("Go", "go")) // true (ignore register)

	// bytes buffer - to work with bytes

	var buf bytes.Buffer

	// Write to buffer
	buf.WriteString("Hello ")
	buf.WriteString("from ")
	buf.Write([]byte("bytes.Buffer"))
	buf.WriteByte('!')
	buf.WriteRune('🔥')

	// Read from buffer
	fmt.Printf("Buffer String: %s\n", buf.String())
	fmt.Printf("Buffer Bytes: %v\n", buf.Bytes())
	fmt.Printf("Buffer Len: %d\n", buf.Len())

	// Read bytes
	firstByte, _ := buf.ReadByte()
	fmt.Printf("First byte: %c\n", firstByte)

	// Read line to delimiter
	buf.Reset()
	buf.WriteString("line1\nline2\nline3")
	line, _ := buf.ReadString('\n')
	fmt.Printf("Read line: %s", line)

	// Custom functions with strings

	// Map - apply function to each character
	encrypted := strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' {
			return r + 1 // a→b, b→c, etc.
		}
		return r
	}, "hello")
	fmt.Printf("Mapped: %s\n", encrypted)

	// FieldsFunc - separation by custom conditions
	custom := strings.FieldsFunc("a1b2c3", func(r rune) bool {
		return unicode.IsDigit(r) // Separate by digits
	})
	fmt.Printf("FieldsFunc: %v\n", custom)

	// Perfomance comparing

	fmt.Println("\nString concatenation")

	// Bad: operator +
	// badResult := ""
	// for i := 0; i < 1000; i++ {
	//     badResult += "x" // O(n²) - each time a new string is created
	// }

	// Good: strings.Builder
	var goodBuilder strings.Builder
	goodBuilder.Grow(1000) // Pre-allocation
	for i := 0; i < 1000; i++ {
		goodBuilder.WriteString("x") // O(n) - amortized time
	}
	goodResult := goodBuilder.String()
	fmt.Printf("Builder created a string with length: %d\n", len(goodResult))

	// Alternative: bytes.Buffer (if You work with bytes)
	var byteBuf bytes.Buffer
	byteBuf.Grow(1000)
	for i := 0; i < 1000; i++ {
		byteBuf.WriteByte('x')
	}
	byteResult := byteBuf.String()
	fmt.Printf("Buffer created a string with length: %d\n", len(byteResult))
}
