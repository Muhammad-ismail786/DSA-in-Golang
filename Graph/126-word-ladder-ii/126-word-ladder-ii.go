package main

import (
	"fmt"
)

func findLadders(beginWord string, endWord string, wordList []string) [][]string {
	parents := make(map[string][]string)
	ans := [][]string{}

	dict := make(map[string]bool)

	for _, word := range wordList {
		dict[word] = true
	}

	if !dict[endWord] {
		return ans
	}

	queue := []string{beginWord}

	visited := make(map[string]bool)
	visited[beginWord] = true

	found := false

	for len(queue) > 0 && !found {
		levelSize := len(queue)
		levelVisited := make(map[string]bool)

		for i := 0; i < levelSize; i++ {
			current := queue[0]
			queue = queue[1:]

			for j := 0; j < len(current); j++ {
				for c := byte('a'); c <= byte('z'); c++ {
					if c == current[j] {
						continue
					}

					nextBytes := []byte(current)
					nextBytes[j] = c
					nextWord := string(nextBytes)

					if dict[nextWord] && !visited[nextWord] {
						parents[nextWord] = append(
							parents[nextWord],
							current,
						)

						if !levelVisited[nextWord] {
							levelVisited[nextWord] = true

							if nextWord == endWord {
								found = true
							} else {
								queue = append(queue, nextWord)
							}
						}
					}
				}
			}
		}

		for word := range levelVisited {
			visited[word] = true
		}
	}

	var dfs func(string, []string)

	dfs = func(word string, path []string) {
		if word == beginWord {
			temp := make([]string, len(path))

			for i := range path {
				temp[i] = path[len(path)-1-i]
			}

			ans = append(ans, temp)
			return
		}

		for _, parent := range parents[word] {
			newPath := append(path, parent)
			dfs(parent, newPath)
		}
	}

	if found {
		dfs(endWord, []string{endWord})
	}

	return ans
}

func main() {
	beginWord := "hit"
	endWord := "cog"

	wordList := []string{
		"hot",
		"dot",
		"dog",
		"lot",
		"log",
		"cog",
	}

	result := findLadders(beginWord, endWord, wordList)

	for _, path := range result {
		for i, word := range path {
			if i > 0 {
				fmt.Print(" -> ")
			}

			fmt.Print(word)
		}

		fmt.Println()
	}
}
