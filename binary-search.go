package main

import "fmt"

func binarySearch(arr []int, target int) int {
    low := 0
    high := len(arr) - 1

    for low <= high {
        mid := low + (high-low)/2

        if arr[mid] == target {
            return mid
        } else if arr[mid] < target {
            low = mid + 1
        } else {
            high = mid - 1
        }
    }

    return -1
}

func main() {
    arr := []int{10, 20, 30, 40, 50, 60, 70}
    target := 40

    result := binarySearch(arr, target)

    if result != -1 {
        fmt.Println("Element found at index:", result)
    } else {
        fmt.Println("Element not found")
    }
}
