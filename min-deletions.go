package main

import (
	"fmt"
	"sort"
)

func minDeletion(s string, k int) int {
	freq := make([]int, 26)

	for _, ch := range s {
		freq[ch-'a']++
	}

	distinct := 0
	for _, f := range freq {
		if f > 0 {
			distinct++
		}
	}

	if distinct <= k {
		return 0
	}

	sort.Ints(freq)

	deletions := 0
	remove := distinct - k

	for _, f := range freq {
		if f > 0 && remove > 0 {
			deletions += f
			remove--
		}
	}

	return deletions
}

func main() {
	s := "abc"
	k := 2

	fmt.Println(minDeletion(s, k))
}
