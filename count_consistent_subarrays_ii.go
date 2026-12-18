package main

import "fmt"

func countConsistent(nums []int) int64 {
	n := len(nums)
	tree := make([]int, 4*n)

	var build func(int, int, int)
	build = func(node, l, r int) {
		if l == r {
			tree[node] = nums[l]
			return
		}
		mid := (l + r) / 2
		build(node*2, l, mid)
		build(node*2+1, mid+1, r)
		tree[node] = tree[node*2] & tree[node*2+1]
	}

	build(1, 0, n-1)

	var findLast func(int, int, int, int, int, int) int
	findLast = func(node, l, r, ql, qr, mask int) int {
		if r < ql || l > qr || (tree[node]&mask) == mask {
			return -1
		}
		if l == r {
			return l
		}
		mid := (l + r) / 2
		res := findLast(node*2+1, mid+1, r, ql, qr, mask)
		if res != -1 {
			return res
		}
		return findLast(node*2, l, mid, ql, qr, mask)
	}

	var findFirst func(int, int, int, int, int, int) int
	findFirst = func(node, l, r, ql, qr, mask int) int {
		if r < ql || l > qr || (tree[node]&mask) == mask {
			return -1
		}
		if l == r {
			return l
		}
		mid := (l + r) / 2
		res := findFirst(node*2, l, mid, ql, qr, mask)
		if res != -1 {
			return res
		}
		return findFirst(node*2+1, mid+1, r, ql, qr, mask)
	}

	prev := make([]int, n)
	next := make([]int, n)
	stack := make([]int, 0, n)

	for i := 0; i < n; i++ {
		for len(stack) > 0 && nums[stack[len(stack)-1]] >= nums[i] {
			stack = stack[:len(stack)-1]
		}
		prev[i] = -1
		if len(stack) > 0 {
			prev[i] = stack[len(stack)-1]
		}
		stack = append(stack, i)
	}

	stack = stack[:0]

	for i := n - 1; i >= 0; i-- {
		for len(stack) > 0 && nums[stack[len(stack)-1]] > nums[i] {
			stack = stack[:len(stack)-1]
		}
		next[i] = n
		if len(stack) > 0 {
			next[i] = stack[len(stack)-1]
		}
		stack = append(stack, i)
	}

	var ans int64

	for i := 0; i < n; i++ {
		mask := nums[i]
		left := prev[i] + 1
		right := next[i] - 1

		badLeft := findLast(1, 0, n-1, left, i-1, mask)
		if badLeft != -1 {
			left = badLeft + 1
		}

		badRight := findFirst(1, 0, n-1, i+1, right, mask)
		if badRight != -1 {
			right = badRight - 1
		}

		ans += int64(i-left+1) * int64(right-i+1)
	}

	return ans
}

func main() {
	nums := []int{5, 3, 1, 2}
	fmt.Println(countConsistent(nums))

	nums = []int{1, 1, 1}
	fmt.Println(countConsistent(nums))

	nums = []int{0}
	fmt.Println(countConsistent(nums))
}
