package main

import "fmt"

// EditDistance calculates minimum operations
// required to convert string a into string b.
func EditDistance(a, b string) int {
	m, n := len(a), len(b)

	dp := make([][]int, m+1)

	for i := range dp {
		dp[i] = make([]int, n+1)
	}

	// Base cases
	for i := 0; i <= m; i++ {
		dp[i][0] = i
	}

	for j := 0; j <= n; j++ {
		dp[0][j] = j
	}

	// DP transitions
	for i := 1; i <= m; i++ {
		for j := 1; j <= n; j++ {
			if a[i-1] == b[j-1] {
				dp[i][j] = dp[i-1][j-1]
			} else {
				insert := dp[i][j-1]
				delete := dp[i-1][j]
				replace := dp[i-1][j-1]

				dp[i][j] = 1 + min(insert, delete, replace)
			}
		}
	}

	return dp[m][n]
}

func min(values ...int) int {
	result := values[0]

	for _, v := range values[1:] {
		if v < result {
			result = v
		}
	}

	return result
}

// Space optimized implementation: O(min(m,n))
func EditDistanceOptimized(a, b string) int {
	if len(a) < len(b) {
		a, b = b, a
	}

	m, n := len(a), len(b)

	prev := make([]int, n+1)
	curr := make([]int, n+1)

	for j := 0; j <= n; j++ {
		prev[j] = j
	}

	for i := 1; i <= m; i++ {
		curr[0] = i

		for j := 1; j <= n; j++ {
			if a[i-1] == b[j-1] {
				curr[j] = prev[j-1]
			} else {
				curr[j] = 1 + min(
					curr[j-1], // Insert
					prev[j],   // Delete
					prev[j-1], // Replace
				)
			}
		}

		prev, curr = curr, prev
	}

	return prev[n]
}

func main() {
	tests := [][2]string{
		{"horse", "ros"},
		{"intention", "execution"},
		{"kitten", "sitting"},
		{"", "hello"},
		{"abc", "abc"},
	}

	for _, test := range tests {
		a, b := test[0], test[1]

		fmt.Printf(
			"%q -> %q : %d\n",
			a,
			b,
			EditDistance(a, b),
		)

		fmt.Printf(
			"Optimized: %d\n",
			EditDistanceOptimized(a, b),
		)
	}
}
