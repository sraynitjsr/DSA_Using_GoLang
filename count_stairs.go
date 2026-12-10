package main

import "fmt"

func countWays(n int) int {
	if n == 0 {
		return 1
	}

	if n < 0 {
		return 0
	}

	dp := make([]int, n+1)

	dp[0] = 1
	dp[1] = 1

	if n >= 2 {
		dp[2] = 2
	}

	for i := 3; i <= n; i++ {
		dp[i] = dp[i-1] + dp[i-2] + dp[i-3]
	}

	return dp[n]
}

func main() {
	n := 5
	fmt.Println(countWays(n))
}
