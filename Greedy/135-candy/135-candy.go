package main

import "fmt"

func candy(ratings []int) int {
	n := len(ratings)

	candies := make([]int, n)

	// Initialize every child with one candy
	for i := range candies {
		candies[i] = 1
	}

	// First pass: Left to Right
	for i := 1; i < n; i++ {
		if ratings[i] > ratings[i-1] {
			candies[i] = candies[i-1] + 1
		}
	}

	// Second pass: Right to Left
	for i := n - 2; i >= 0; i-- {
		if ratings[i] > ratings[i+1] {
			if candies[i] < candies[i+1]+1 {
				candies[i] = candies[i+1] + 1
			}
		}
	}

	// Calculate total candies
	total := 0

	for _, c := range candies {
		total += c
	}

	return total
}

func main() {
	ratings1 := []int{1, 0, 2}
	ratings2 := []int{1, 2, 2}

	fmt.Println("Example 1:", candy(ratings1))
	fmt.Println("Example 2:", candy(ratings2))
}
