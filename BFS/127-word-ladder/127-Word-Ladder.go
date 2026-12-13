package main

import (
	"fmt"
)

type QueueItem struct {
	word  string
	steps int
}

func ladderLength(beginWord string, endWord string, wordList []string) int {
	words := make(map[string]bool)

	for _, word := range wordList {
		words[word] = true
	}

	if !words[endWord] {
		return 0
	}

	queue := []QueueItem{
		{word: beginWord, steps: 1},
	}

	visited := make(map[string]bool)
	visited[beginWord] = true

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]

		word := current.word
		steps := current.steps

		if word == endWord {
			return steps
		}

		for i := 0; i < len(word); i++ {
			original := word[i]

			for ch := byte('a'); ch <= 'z'; ch++ {
				newWord := []byte(word)
				newWord[i] = ch

				nextWord := string(newWord)

				if words[nextWord] && !visited[nextWord] {
					visited[nextWord] = true

					queue = append(queue, QueueItem{
						word:  nextWord,
						steps: steps + 1,
					})
				}
			}

			_ = original
		}
	}

	return 0
}

func main() {
	beginWord := "hit"
	endWord := "cog"

	wordList := []string{
		"hot", "dot", "dog", "lot", "log", "cog",
	}

	result := ladderLength(beginWord, endWord, wordList)

	fmt.Println("Shortest Transformation Length:", result)
}
