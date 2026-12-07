package main

import "fmt"

type FenwickTree struct {
    tree []int
    n    int
}

func NewFenwickTree(n int) *FenwickTree {
    return &FenwickTree{
        tree: make([]int, n+1),
        n:    n,
    }
}

func (f *FenwickTree) Update(index, delta int) {
    for index <= f.n {
        f.tree[index] += delta
        index += index & -index
    }
}

func (f *FenwickTree) Query(index int) int {
    sum := 0

    for index > 0 {
        sum += f.tree[index]
        index -= index & -index
    }

    return sum
}

func (f *FenwickTree) RangeSum(left, right int) int {
    return f.Query(right) - f.Query(left-1)
}

func main() {
    nums := []int{1, 3, 5, 7, 9, 11}

    ft := NewFenwickTree(len(nums))

    for i, val := range nums {
        ft.Update(i+1, val)
    }

    fmt.Println(ft.Query(3))
    fmt.Println(ft.RangeSum(2, 5))

    ft.Update(3, 5)

    fmt.Println(ft.Query(3))
    fmt.Println(ft.RangeSum(2, 5))
}
