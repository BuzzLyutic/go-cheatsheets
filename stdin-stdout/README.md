# STDIN/STDOUT - Input and Output Operations

[← Back to Contents](../README.md)

## Core I/O Packages

### 1. **fmt** - Formatted I/O

- **When to use**: Simple cases, debugging, small data volumes
- **Performance**: Low (uses reflection)
- **Pros**: Convenience, readability
- **Cons**: Slow, high memory allocations

### 2. **bufio** - Buffered I/O

- **When to use**: Large data volumes, line-by-line reading, concurrent tasks
- **Performance**: High
- **Pros**: Efficient memory handling, fast reading
- **Cons**: Requires more code

### 3. **os** - Direct File Descriptor Operations

- **When to use**: Low-level operations, binary data
- **Performance**: Medium
- **Pros**: Full control
- **Cons**: No buffering by default

### 4. **strings/bytes** - String and Byte Manipulation

- **When to use**: Parsing, string manipulations
- **Performance**: High (when used correctly)
- **Pros**: Many utilities, efficient Builder
- **Cons**: strings create copies (immutable)

### 5. **strconv** - Type Conversion

- **When to use**: Converting strings to numbers and vice versa
- **Performance**: High
- **Pros**: Faster than fmt, error control
- **Cons**: Conversion only, no formatting

---

## Performance Recommendations

**From fastest to slowest:**

1. **strconv** (for number conversion)
2. **bufio.Scanner/Reader** (for reading)
3. **strings.Builder/bytes.Buffer** (for string building)
4. **fmt with buffering** (compromise)
5. **fmt direct** (slowest)

---

## Best Practices

### Reading Data
Small data → fmt.Scan
Line-by-line → bufio.Scanner
Large data → bufio.Reader
Tokens/words → bufio.Scanner with ScanWords

text


### Writing Data
Debug/logs → fmt.Println
Many write ops → bufio.Writer
String building → strings.Builder
Formatted output → fmt.Fprintf with buffer

text


---

## Critical Points

1. ✅ **Always use bufio for large data**
2. ✅ **Don't concatenate strings with +** (use Builder)
3. ✅ **strconv.Atoi() is faster than fmt.Sscanf()**
4. ✅ **Flush buffers before program exit**
5. ✅ **Always check errors during parsing**

---

## Running Examples

```bash
# Navigate to examples
cd go/cheatsheets/stdin-stdout/examples/

# Run examples
go run practice_tasks.go
```

---