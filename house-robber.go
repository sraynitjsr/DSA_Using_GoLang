package main

import "fmt"

func rob(nums []int) int {
	prev2, prev1 := 0, 0

	for _, num := range nums {
		current := max(prev1, num+prev2)

		prev2 = prev1
		prev1 = current
	}

	return prev1
}

func main() {
	nums := []int{2, 7, 9, 3, 1}

	fmt.Println(rob(nums))
}
