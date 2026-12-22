package main

import "fmt"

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

	// Initialize DP arrays
	buy := make([]int, k+1)
	sell := make([]int, k+1)

	// Initialize buying states
	for t := 1; t <= k; t++ {
		buy[t] = -1 << 60
	}

	for _, price := range prices {
		for t := 1; t <= k; t++ {

			// Buying state
			if sell[t-1]-price > buy[t] {
				buy[t] = sell[t-1] - price
			}

			// Selling state
			if buy[t]+price > sell[t] {
				sell[t] = buy[t] + price
			}
		}
	}

	return sell[k]
}

func main() {
	k := 2
	prices := []int{3, 2, 6, 5, 0, 3}

	result := maxProfit(k, prices)

	fmt.Println("Maximum Profit:", result)
}
