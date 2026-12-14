
func minCut(s string) int {
	n := len(s)

	palindrome := make([][]bool, n)
	for i := range palindrome {
		palindrome[i] = make([]bool, n)
	}

	dp := make([]int, n)

	for i := 0; i < n; i++ {
		dp[i] = i

		for j := 0; j <= i; j++ {
			if s[j] == s[i] &&
				(i-j <= 2 || palindrome[j+1][i-1]) {

				palindrome[j][i] = true

				if j == 0 {
					dp[i] = 0
				} else {
					cuts := dp[j-1] + 1

					if cuts < dp[i] {
						dp[i] = cuts
					}
				}
			}
		}
	}

	return dp[n-1]
}
