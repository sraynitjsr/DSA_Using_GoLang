package main

import "fmt"

type SegmentTree struct {
	tree []int
	n    int
}

func NewSegmentTree(arr []int) *SegmentTree {
	n := len(arr)

	st := &SegmentTree{
		tree: make([]int, 4*n),
		n:    n,
	}

	if n > 0 {
		st.build(arr, 0, 0, n-1)
	}

	return st
}

// Build Segment Tree
func (st *SegmentTree) build(arr []int, node, start, end int) {
	if start == end {
		st.tree[node] = arr[start]
		return
	}

	mid := (start + end) / 2

	st.build(arr, 2*node+1, start, mid)
	st.build(arr, 2*node+2, mid+1, end)

	st.tree[node] = st.tree[2*node+1] + st.tree[2*node+2]
}

// Range Sum Query
func (st *SegmentTree) Query(
	node, start, end, left, right int,
) int {
	if right < start || left > end {
		return 0
	}

	if left <= start && end <= right {
		return st.tree[node]
	}

	mid := (start + end) / 2

	leftSum := st.Query(
		2*node+1, start, mid, left, right,
	)

	rightSum := st.Query(
		2*node+2, mid+1, end, left, right,
	)

	return leftSum + rightSum
}

// Update Array Element
func (st *SegmentTree) Update(
	node, start, end, index, value int,
) {
	if start == end {
		st.tree[node] = value
		return
	}

	mid := (start + end) / 2

	if index <= mid {
		st.Update(2*node+1, start, mid, index, value)
	} else {
		st.Update(2*node+2, mid+1, end, index, value)
	}

	st.tree[node] = st.tree[2*node+1] +
		st.tree[2*node+2]
}

// Public Query Function
func (st *SegmentTree) RangeSum(left, right int) int {
	if st.n == 0 || left < 0 || right >= st.n || left > right {
		panic("invalid query range")
	}

	return st.Query(0, 0, st.n-1, left, right)
}

// Public Update Function
func (st *SegmentTree) PointUpdate(index, value int) {
	if index < 0 || index >= st.n {
		panic("invalid update index")
	}

	st.Update(0, 0, st.n-1, index, value)
}

func main() {
	arr := []int{1, 3, 5, 7, 9, 11}

	st := NewSegmentTree(arr)

	fmt.Println("Initial Array:", arr)

	fmt.Println("Sum [1, 3]:", st.RangeSum(1, 3))
	fmt.Println("Sum [0, 5]:", st.RangeSum(0, 5))

	st.PointUpdate(2, 10)

	fmt.Println("After Updating index 2 to 10")
	fmt.Println("Sum [1, 3]:", st.RangeSum(1, 3))
	fmt.Println("Sum [0, 5]:", st.RangeSum(0, 5))
}
