package main

import (
	"fmt"
	"strconv"
)

func getPermutation(n int, k int) string {
	nums := make([]int, 0, n)
	fact := 1

	// Create numbers and calculate factorial
	for i := 1; i < n; i++ {
		fact *= i
		nums = append(nums, i)
	}

	nums = append(nums, n)

	// Convert k into zero-based indexing
	k--

	ans := ""

	for len(nums) > 0 {

		index := k / fact

		ans += strconv.Itoa(nums[index])

		nums = append(nums[:index], nums[index+1:]...)

		if len(nums) == 0 {
			break
		}

		k %= fact

		fact /= len(nums)
	}

	return ans
}

func main() {
	var n, k int

	fmt.Print("Enter n: ")
	fmt.Scan(&n)

	fmt.Print("Enter k: ")
	fmt.Scan(&k)

	result := getPermutation(n, k)

	fmt.Println("Kth Permutation:", result)
}
