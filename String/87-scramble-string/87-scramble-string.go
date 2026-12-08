package main

import "fmt"

func isScramble(s1 string, s2 string) bool {
	memo := make(map[string]bool)
	visited := make(map[string]bool)

	var solve func(string, string) bool

	solve = func(a, b string) bool {
		if a == b {
			return true
		}

		if len(a) != len(b) {
			return false
		}

		// Check character frequencies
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

		// Memoization
		key := a + "#" + b

		if visited[key] {
			return memo[key]
		}

		visited[key] = true

		n := len(a)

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

func main() {
	s1 := "great"
	s2 := "rgeat"

	fmt.Println(isScramble(s1, s2))
}
