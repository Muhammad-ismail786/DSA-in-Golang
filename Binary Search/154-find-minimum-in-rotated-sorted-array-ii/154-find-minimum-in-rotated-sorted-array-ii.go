package main

import "fmt"

func findMin(nums []int) int {
	left := 0
	right := len(nums) - 1

	for left < right {
		mid := left + (right-left)/2

		if nums[mid] < nums[right] {
			right = mid
		} else if nums[mid] > nums[right] {
			left = mid + 1
		} else {
			right--
		}
	}

	return nums[left]
}

func main() {
	nums := []int{2, 2, 2, 0, 1}

	result := findMin(nums)

	fmt.Println("Minimum Element:", result)
}
