package main

import "fmt"

func longestRepeating(s string, queryCharacters string, queryIndices []int) []int {
	n := len(s)

	type Node struct {
		pre, suf, best int
		left, right    byte
		length         int
	}

	tree := make([]Node, 4*n)

	var merge func(Node, Node) Node
	merge = func(a, b Node) Node {
		res := Node{
			left:   a.left,
			right:  b.right,
			length: a.length + b.length,
			pre:    a.pre,
			suf:    b.suf,
			best:   max(a.best, b.best),
		}

		if a.right == b.left {
			res.best = max(res.best, a.suf+b.pre)

			if a.pre == a.length {
				res.pre = a.length + b.pre
			}

			if b.suf == b.length {
				res.suf = b.length + a.suf
			}
		}

		return res
	}

	var build func(int, int, int)
	build = func(node, l, r int) {
		if l == r {
			tree[node] = Node{
				pre: 1, suf: 1, best: 1,
				left: s[l], right: s[l], length: 1,
			}
			return
		}

		mid := (l + r) / 2
		build(node*2, l, mid)
		build(node*2+1, mid+1, r)
		tree[node] = merge(tree[node*2], tree[node*2+1])
	}

	var update func(int, int, int, int, byte)
	update = func(node, l, r, idx int, ch byte) {
		if l == r {
			tree[node] = Node{
				pre: 1, suf: 1, best: 1,
				left: ch, right: ch, length: 1,
			}
			return
		}

		mid := (l + r) / 2

		if idx <= mid {
			update(node*2, l, mid, idx, ch)
		} else {
			update(node*2+1, mid+1, r, idx, ch)
		}

		tree[node] = merge(tree[node*2], tree[node*2+1])
	}

	build(1, 0, n-1)

	ans := make([]int, len(queryIndices))

	for i, idx := range queryIndices {
		update(1, 0, n-1, idx, queryCharacters[i])
		ans[i] = tree[1].best
	}

	return ans
}

func main() {
	s := "babacc"
	queryCharacters := "bcb"
	queryIndices := []int{1, 3, 3}

	fmt.Println(longestRepeating(s, queryCharacters, queryIndices))
}
