package main

func canMakeSubsequence(s string, t string) bool {
	n := len(s)
	m := len(t)

	if n > m {
		return false
	}

	prefix := make([]int, m+1)
	suffix := make([]int, m+1)

	i := 0

	for j := 0; j < m; j++ {
		if i < n && s[i] == t[j] {
			i++
		}
		prefix[j+1] = i
	}

	if i == n {
		return true
	}

	i = n - 1

	for j := m - 1; j >= 0; j-- {
		if i >= 0 && s[i] == t[j] {
			i--
		}
		suffix[j] = n - 1 - i
	}

	for j := 0; j < m; j++ {
		if prefix[j]+suffix[j+1] >= n-1 {
			return true
		}
	}

	return false
}
