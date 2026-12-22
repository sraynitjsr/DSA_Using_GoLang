package main

import "fmt"

func selectFirstRows(employees [][]interface{}) [][]interface{} {
	if len(employees) < 3 {
		return employees
	}
	return employees[:3]
}

func main() {
	employees := [][]interface{}{
		{1, "John", 25},
		{2, "Alice", 30},
		{3, "Bob", 28},
		{4, "David", 35},
	}

	result := selectFirstRows(employees)

	for _, row := range result {
		fmt.Println(row)
	}
}
