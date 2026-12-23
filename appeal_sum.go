package main

import "fmt"

func appealSum(s string) int64 {
	last := [26]int{}
	var ans int64

	for i := range last {
		last[i] = -1
	}

	for i := 0; i < len(s); i++ {
		c := s[i] - 'a'
		ans += int64(i-last[c]) * int64(len(s)-i)
		last[c] = i
	}

	return ans
}

func main() {
	s := "abbca"
	fmt.Println(appealSum(s))
}
