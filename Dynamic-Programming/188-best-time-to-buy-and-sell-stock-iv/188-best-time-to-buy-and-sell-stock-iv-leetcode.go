
func maxProfit(k int, prices []int) int {

	n := len(prices)

	// Unlimited transactions optimization
	if k >= n/2 {
		profit := 0

		for i := 1; i < n; i++ {
			if prices[i] > prices[i-1] {
				profit += prices[i] - prices[i-1]
			}
		}

		return profit
	}

	buy := make([]int, k+1)
	sell := make([]int, k+1)

	// Initialize buying states
	for t := 1; t <= k; t++ {
		buy[t] = -1 << 60
	}

	for _, price := range prices {

		for t := 1; t <= k; t++ {

			// Update buying state
			buy[t] = max(
				buy[t],
				sell[t-1]-price,
			)

			// Update selling state
			sell[t] = max(
				sell[t],
				buy[t]+price,
			)
		}
	}

	return sell[k]
}
