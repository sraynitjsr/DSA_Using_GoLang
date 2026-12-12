package main

import (
	"fmt"
	"sort"
)

func maxProduct(nums []int) int64 {
	sort.Ints(nums)

	n := len(nums)
	m := int64(100000)

	a := int64(nums[n-1])
	b := int64(nums[n-2])
	c := int64(nums[n-3])
	d := int64(nums[0])
	e := int64(nums[1])

	ans := m * max(a*b, d*e)

	ans = max(ans, -m*min(a*b, d*e))
	ans = max(ans, m*a*d)
	ans = max(ans, -m*a*d)

	_ = c
	return ans
}

func main() {
	fmt.Println(maxProduct([]int{-5, 7, 0}))
	fmt.Println(maxProduct([]int{-4, -2, -1, -3}))
	fmt.Println(maxProduct([]int{0, 10, 0}))
}
