package main

func isMatch(s string, p string) bool {
	n := len(s)
	m := len(p)

	dp := make([][]bool, n+1)
	for i := range dp {
		dp[i] = make([]bool, m+1)
	}

	dp[0][0] = true

	for j := 1; j <= m; j++ {
		if p[j-1] == '*' {
			dp[0][j] = dp[0][j-1]
		}
	}

	for i := 1; i <= n; i++ {
		for j := 1; j <= m; j++ {
			a := s[i-1]
			b := p[j-1]

			if b == '?' || a == b {
				dp[i][j] = dp[i-1][j-1]
			} else if b == '*' {
				dp[i][j] = dp[i-1][j] || dp[i][j-1]
			}
		}
	}

	return dp[n][m]
}
