package main

func minimumCost(nums []int, cost []int, k int) int64 {
	n := len(nums)

	p := make([]int64, n+1)
	c := make([]int64, n+1)

	for i := 0; i < n; i++ {
		p[i+1] = p[i] + int64(nums[i])
		c[i+1] = c[i] + int64(cost[i])
	}

	const INF int64 = 1 << 62

	type Line struct {
		m, b int64
	}

	eval := func(l Line, x int64) int64 {
		return l.m*x + l.b
	}

	bad := func(a, b, d Line) bool {
		return (b.b-a.b)*(b.m-d.m) >=
			(d.b-b.b)*(a.m-b.m)
	}

	prev := make([]int64, n+1)
	curr := make([]int64, n+1)

	for i := range prev {
		prev[i] = INF
	}
	prev[0] = 0

	ans := INF

	for t := 1; t <= n; t++ {
		for i := range curr {
			curr[i] = INF
		}

		hull := make([]Line, 0, n+1)
		head := 0

		for i := t; i <= n; i++ {
			j := i - 1

			if prev[j] != INF {
				line := Line{-c[j], prev[j]}

				for len(hull)-head >= 2 &&
					bad(hull[len(hull)-2], hull[len(hull)-1], line) {
					hull = hull[:len(hull)-1]
				}

				hull = append(hull, line)
			}

			x := p[i] + int64(k*t)

			for len(hull)-head >= 2 &&
				eval(hull[head+1], x) <= eval(hull[head], x) {
				head++
			}

			if head < len(hull) {
				curr[i] = x*c[i] + eval(hull[head], x)
			}
		}

		if curr[n] < ans {
			ans = curr[n]
		}

		prev, curr = curr, prev
	}

	return ans
}
