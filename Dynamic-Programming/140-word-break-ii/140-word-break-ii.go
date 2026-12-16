package main

import "fmt"

func wordBreak(s string, wordDict []string) []string {
	wordSet := make(map[string]bool)

	for _, word := range wordDict {
		wordSet[word] = true
	}

	memo := make(map[int][]string)
	visited := make(map[int]bool)

	var solve func(int) []string

	solve = func(start int) []string {
		if start == len(s) {
			return []string{""}
		}

		if visited[start] {
			return memo[start]
		}

		visited[start] = true

		result := []string{}
		word := ""

		for i := start; i < len(s); i++ {
			word += string(s[i])

			if wordSet[word] {
				suffixes := solve(i + 1)

				for _, suffix := range suffixes {
					if suffix == "" {
						result = append(result, word)
					} else {
						result = append(result, word+" "+suffix)
					}
				}
			}
		}

		memo[start] = result
		return result
	}

	return solve(0)
}

func main() {
	s := "catsanddog"

	wordDict := []string{
		"cat", "cats", "and", "sand", "dog",
	}

	result := wordBreak(s, wordDict)

	fmt.Println("Possible sentences:")

	for _, sentence := range result {
		fmt.Println(sentence)
	}
}
