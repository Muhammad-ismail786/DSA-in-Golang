package main

import "fmt"

func numDistinct(s string, t string) int {
	m := len(s)
	n := len(t)

	dp := make([][]int, m+1)

	for i := range dp {
		dp[i] = make([]int, n+1)
	}

	// Empty string can be formed in exactly one way
	for i := 0; i <= m; i++ {
		dp[i][0] = 1
	}

	for i := 1; i <= m; i++ {
		for j := 1; j <= n; j++ {

			// Skip current character of s
			dp[i][j] = dp[i-1][j]

			// If characters match, include it too
			if s[i-1] == t[j-1] {
				dp[i][j] += dp[i-1][j-1]
			}
		}
	}

	return dp[m][n]
}

func main() {
	s := "rabbbit"
	t := "rabbit"

	fmt.Println(numDistinct(s, t))
}
