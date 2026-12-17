
package main

import (
	"fmt"
	"strings"
)

func numberToWords(num int) string {
	if num == 0 {
		return "Zero"
	}

	ones := []string{
		"", "One", "Two", "Three", "Four", "Five",
		"Six", "Seven", "Eight", "Nine", "Ten",
		"Eleven", "Twelve", "Thirteen", "Fourteen",
		"Fifteen", "Sixteen", "Seventeen", "Eighteen", "Nineteen",
	}

	tens := []string{
		"", "", "Twenty", "Thirty", "Forty",
		"Fifty", "Sixty", "Seventy", "Eighty", "Ninety",
	}

	thousands := []string{"", "Thousand", "Million", "Billion"}

	var helper func(int) string

	helper = func(n int) string {
		if n == 0 {
			return ""
		}

		if n < 20 {
			return ones[n]
		}

		if n < 100 {
			return strings.TrimSpace(tens[n/10] + " " + helper(n%10))
		}

		return strings.TrimSpace(ones[n/100] + " Hundred " + helper(n%100))
	}

	result := []string{}
	i := 0

	for num > 0 {
		if num%1000 != 0 {
			part := helper(num % 1000)

			if thousands[i] != "" {
				part += " " + thousands[i]
			}

			result = append([]string{part}, result...)
		}

		num /= 1000
		i++
	}

	return strings.Join(result, " ")
}

func main() {
	tests := []int{
		123,
		12345,
		1234567,
		20,
		100,
		1000,
		50868,
		1000000,
		1000000000,
	}

	for _, num := range tests {
		fmt.Printf("%d: %s\n", num, numberToWords(num))
	}
}
