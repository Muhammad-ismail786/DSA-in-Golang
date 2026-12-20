package main

import "fmt"

func calculateMinimumHP(dungeon [][]int) int {
	m := len(dungeon)
	n := len(dungeon[0])

	maxInt := int(^uint(0) >> 1)

	dp := make([][]int, m+1)

	for i := range dp {
		dp[i] = make([]int, n+1)

		for j := range dp[i] {
			dp[i][j] = maxInt
		}
	}

	dp[m][n-1] = 1
	dp[m-1][n] = 1

	for i := m - 1; i >= 0; i-- {
		for j := n - 1; j >= 0; j-- {

			nextHealth := min(dp[i+1][j], dp[i][j+1])

			dp[i][j] = max(1, nextHealth-dungeon[i][j])
		}
	}

	return dp[0][0]
}

func main() {
	dungeon := [][]int{
		{-2, -3, 3},
		{-5, -10, 1},
		{10, 30, -5},
	}

	result := calculateMinimumHP(dungeon)

	fmt.Println("Minimum Initial Health:", result)
}
