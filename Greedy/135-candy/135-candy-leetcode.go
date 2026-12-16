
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
