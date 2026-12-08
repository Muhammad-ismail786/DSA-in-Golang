
func isScramble(s1 string, s2 string) bool {

	memo := make(map[string]bool)
	visited := make(map[string]bool)

	var solve func(string, string) bool

	solve = func(a, b string) bool {

		// Case 1: Both strings are equal
		if a == b {
			return true
		}

		// Case 2: Different lengths
		if len(a) != len(b) {
			return false
		}

		// Case 3: Check character frequencies
		count := [26]int{}

		for i := 0; i < len(a); i++ {
			count[a[i]-'a']++
			count[b[i]-'a']--
		}

		for _, v := range count {
			if v != 0 {
				return false
			}
		}

		// Case 4: Check memoization
		key := a + "#" + b

		if visited[key] {
			return memo[key]
		}

		visited[key] = true

		n := len(a)

		// Try every possible split
		for i := 1; i < n; i++ {

			// Without swapping
			withoutSwap :=
				solve(a[:i], b[:i]) &&
					solve(a[i:], b[i:])

			if withoutSwap {
				memo[key] = true
				return true
			}

			// With swapping
			withSwap :=
				solve(a[:i], b[n-i:]) &&
					solve(a[i:], b[:n-i])

			if withSwap {
				memo[key] = true
				return true
			}
		}

		memo[key] = false
		return false
	}

	return solve(s1, s2)
}
