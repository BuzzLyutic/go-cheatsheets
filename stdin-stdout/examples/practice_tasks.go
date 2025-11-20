package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	// ===== ЗАДАЧА 1: Чтение чисел из одной строки =====
	// Входные данные: "1 2 3 4 5"
	// Результат: []int{1, 2, 3, 4, 5}
	
	fmt.Println("=== Задача 1: Парсинг чисел ===")
	fmt.Print("Введите числа через пробел: ")
	
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan()
	input := scanner.Text()
	
	numbers := parseNumbers(input)
	fmt.Printf("Распарсенные числа: %v\n", numbers)
	fmt.Printf("Сумма: %d\n", sum(numbers))
	
	// ===== ЗАДАЧА 2: Чтение матрицы =====
	// Первая строка: n m (размеры)
	// Следующие n строк: по m чисел
	
	fmt.Println("\n=== Задача 2: Чтение матрицы ===")
	fmt.Println("Введите размеры (n m):")
	
	scanner.Scan()
	dims := parseNumbers(scanner.Text())
	if len(dims) != 2 {
		fmt.Println("Ошибка: нужно 2 числа")
		return
	}
	
	n, m := dims[0], dims[1]
	matrix := make([][]int, n)
	
	fmt.Printf("Введите %d строк по %d чисел:\n", n, m)
	for i := 0; i < n; i++ {
		scanner.Scan()
		matrix[i] = parseNumbers(scanner.Text())
		if len(matrix[i]) != m {
			fmt.Printf("Ошибка: ожидалось %d чисел\n", m)
			return
		}
	}
	
	printMatrix(matrix)
	
	// ===== ЗАДАЧА 3: Форматированный вывод таблицы =====
	
	fmt.Println("\n=== Задача 3: Таблица умножения ===")
	
	writer := bufio.NewWriter(os.Stdout)
	printMultiplicationTable(writer, 10)
	writer.Flush()
	
	// ===== ЗАДАЧА 4: Обработка CSV =====
	
	fmt.Println("\n=== Задача 4: CSV парсинг ===")
	fmt.Println("Введите CSV строку (name,age,city):")
	
	scanner.Scan()
	csvLine := scanner.Text()
	
	person := parseCSV(csvLine)
	fmt.Printf("Распарсено: %+v\n", person)
	
	// ===== ЗАДАЧА 5: Быстрый вывод больших данных =====
	
	fmt.Println("\n=== Задача 5: Массовый вывод ===")
	fmt.Print("Сколько строк вывести? ")
	
	scanner.Scan()
	count, _ := strconv.Atoi(scanner.Text())
	
	fastPrint(count)
}

// parseNumbers - парсинг чисел из строки
func parseNumbers(s string) []int {
	fields := strings.Fields(s) // Разделение по пробелам
	numbers := make([]int, 0, len(fields))
	
	for _, field := range fields {
		if num, err := strconv.Atoi(field); err == nil {
			numbers = append(numbers, num)
		} else {
			fmt.Fprintf(os.Stderr, "Предупреждение: '%s' не число\n", field)
		}
	}
	
	return numbers
}

// sum - сумма чисел
func sum(numbers []int) int {
	total := 0
	for _, num := range numbers {
		total += num
	}
	return total
}

// printMatrix - красивый вывод матрицы
func printMatrix(matrix [][]int) {
	fmt.Println("Матрица:")
	for i, row := range matrix {
		fmt.Printf("Строка %d: ", i+1)
		for _, val := range row {
			fmt.Printf("%4d ", val) // Выравнивание по 4 символа
		}
		fmt.Println()
	}
}

// printMultiplicationTable - таблица умножения с буферизацией
func printMultiplicationTable(w *bufio.Writer, size int) {
	// Заголовок
	w.WriteString("   |")
	for i := 1; i <= size; i++ {
		fmt.Fprintf(w, "%4d", i)
	}
	w.WriteString("\n")
	
	// Разделитель
	w.WriteString("---+")
	w.WriteString(strings.Repeat("----", size))
	w.WriteString("\n")
	
	// Строки таблицы
	for i := 1; i <= size; i++ {
		fmt.Fprintf(w, "%2d |", i)
		for j := 1; j <= size; j++ {
			fmt.Fprintf(w, "%4d", i*j)
		}
		w.WriteString("\n")
	}
}

// Person - структура для CSV
type Person struct {
	Name string
	Age  int
	City string
}

// parseCSV - парсинг CSV строки
func parseCSV(line string) Person {
	parts := strings.Split(line, ",")
	
	person := Person{}
	
	if len(parts) > 0 {
		person.Name = strings.TrimSpace(parts[0])
	}
	if len(parts) > 1 {
		age, _ := strconv.Atoi(strings.TrimSpace(parts[1]))
		person.Age = age
	}
	if len(parts) > 2 {
		person.City = strings.TrimSpace(parts[2])
	}
	
	return person
}

// fastPrint - эффективный вывод большого количества строк
func fastPrint(count int) {
	writer := bufio.NewWriterSize(os.Stdout, 65536) // Буфер 64KB
	defer writer.Flush() // Гарантируем Flush при выходе
	
	var builder strings.Builder
	builder.Grow(50) // Примерный размер одной строки
	
	for i := 1; i <= count; i++ {
		// Сброс builder для повторного использования
		builder.Reset()
		
		// Формируем строку
		builder.WriteString("Line ")
		builder.WriteString(strconv.Itoa(i))
		builder.WriteString(": ")
		builder.WriteString(strings.Repeat("*", i%20))
		builder.WriteString("\n")
		
		// Записываем в буфер
		writer.WriteString(builder.String())
		
		// Периодический flush (опционально)
		if i%1000 == 0 {
			writer.Flush()
		}
	}
}