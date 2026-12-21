package main

func possiblyEquals(s1 string, s2 string) bool {
	memo := make(map[[3]int]bool)
	seen := make(map[[3]int]bool)

	var dfs func(i, j, diff int) bool

	dfs = func(i, j, diff int) bool {
		key := [3]int{i, j, diff}

		if seen[key] {
			return memo[key]
		}
		seen[key] = true

		if i == len(s1) && j == len(s2) {
			return diff == 0
		}

		// Process numbers in s1.
		if i < len(s1) && s1[i] >= '0' && s1[i] <= '9' {
			num := 0
			for k := i; k < len(s1) && s1[k] >= '0' && s1[k] <= '9'; k++ {
				num = num*10 + int(s1[k]-'0')
				if dfs(k+1, j, diff+num) {
					memo[key] = true
					return true
				}
			}
		} else if i < len(s1) && diff < 0 {
			if dfs(i+1, j, diff+1) {
				memo[key] = true
				return true
			}
		}

		// Process numbers in s2.
		if j < len(s2) && s2[j] >= '0' && s2[j] <= '9' {
			num := 0
			for k := j; k < len(s2) && s2[k] >= '0' && s2[k] <= '9'; k++ {
				num = num*10 + int(s2[k]-'0')
				if dfs(i, k+1, diff-num) {
					memo[key] = true
					return true
				}
			}
		} else if j < len(s2) && diff > 0 {
			if dfs(i, j+1, diff-1) {
				memo[key] = true
				return true
			}
		}

		// Match literal characters.
		if i < len(s1) && j < len(s2) && diff == 0 &&
			s1[i] == s2[j] &&
			s1[i] >= 'a' && s1[i] <= 'z' {
			if dfs(i+1, j+1, 0) {
				memo[key] = true
				return true
			}
		}

		return false
	}

	return dfs(0, 0, 0)
}
