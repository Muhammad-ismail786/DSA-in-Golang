package main

import "fmt"

func minWindow(s string, t string) string {
	if len(s) < len(t) {
		return ""
	}

	freq := make([]int, 128)

	for i := 0; i < len(t); i++ {
		freq[t[i]]++
	}

	left := 0
	required := len(t)

	minLength := len(s) + 1
	start := 0

	for right := 0; right < len(s); right++ {

		if freq[s[right]] > 0 {
			required--
		}

		freq[s[right]]--

		for required == 0 {
			windowLength := right - left + 1

			if windowLength < minLength {
				minLength = windowLength
				start = left
			}

			freq[s[left]]++

			if freq[s[left]] > 0 {
				required++
			}

			left++
		}
	}

	if minLength == len(s)+1 {
		return ""
	}

	return s[start : start+minLength]
}

func main() {
	s := "ADOBECODEBANC"
	t := "ABC"

	result := minWindow(s, t)

	fmt.Println("String s:", s)
	fmt.Println("String t:", t)
	fmt.Println("Minimum Window:", result)
}
