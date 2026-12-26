package main

import "fmt"

func shortestPalindromeRunnable(s string) string {
	rev := []byte(s)

	for i, j := 0, len(rev)-1; i < j; i, j = i+1, j-1 {
		rev[i], rev[j] = rev[j], rev[i]
	}

	combined := s + "#" + string(rev)

	lps := make([]int, len(combined))

	length := 0

	for i := 1; i < len(combined); {
		if combined[i] == combined[length] {
			length++
			lps[i] = length
			i++
		} else {
			if length != 0 {
				length = lps[length-1]
			} else {
				lps[i] = 0
				i++
			}
		}
	}

	longestPalindrome := lps[len(lps)-1]

	remaining := []byte(s[longestPalindrome:])

	for i, j := 0, len(remaining)-1; i < j; i, j = i+1, j-1 {
		remaining[i], remaining[j] = remaining[j], remaining[i]
	}

	return string(remaining) + s
}

func main() {
	testCases := []struct {
		input    string
		expected string
	}{
		{"aacecaaa", "aaacecaaa"},
		{"abcd", "dcbabcd"},
		{"a", "a"},
		{"", ""},
		{"abb", "bbabb"},
	}

	for i, tc := range testCases {
		result := shortestPalindromeRunnable(tc.input)

		status := "FAILED"
		if result == tc.expected {
			status = "PASSED"
		}

		fmt.Printf("Test Case %d: %s\n", i+1, status)
		fmt.Printf("Input: %q\n", tc.input)
		fmt.Printf("Output: %q\n", result)
		fmt.Printf("Expected: %q\n", tc.expected)
		fmt.Println("------------------------")
	}
}
