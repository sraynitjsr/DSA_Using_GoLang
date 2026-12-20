package main

import "fmt"

func subArrayRanges(nums []int) int64 {
    n := len(nums)
    var minSum, maxSum int64

    stack := []int{}

    for i := 0; i <= n; i++ {
        for len(stack) > 0 && (i == n || nums[stack[len(stack)-1]] >= nums[i]) {
            mid := stack[len(stack)-1]
            stack = stack[:len(stack)-1]

            left := -1
            if len(stack) > 0 {
                left = stack[len(stack)-1]
            }

            count := int64(mid-left) * int64(i-mid)
            minSum += int64(nums[mid]) * count
        }

        if i < n {
            stack = append(stack, i)
        }
    }

    stack = []int{}

    for i := 0; i <= n; i++ {
        for len(stack) > 0 && (i == n || nums[stack[len(stack)-1]] <= nums[i]) {
            mid := stack[len(stack)-1]
            stack = stack[:len(stack)-1]

            left := -1
            if len(stack) > 0 {
                left = stack[len(stack)-1]
            }

            count := int64(mid-left) * int64(i-mid)
            maxSum += int64(nums[mid]) * count
        }

        if i < n {
            stack = append(stack, i)
        }
    }

    return maxSum - minSum
}

func main() {
    nums := []int{1, 2, 3}
    fmt.Println(subArrayRanges(nums))
}
