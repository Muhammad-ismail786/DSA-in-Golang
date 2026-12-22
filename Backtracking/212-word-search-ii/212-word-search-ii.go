package main

import "fmt"

type TrieNode struct {
	children [26]*TrieNode
	word     string
}

type Solution struct{}

func (s *Solution) dfs(
	board [][]byte,
	row, col int,
	node *TrieNode,
	result *[]string,
) {
	char := board[row][col]

	if char == '#' {
		return
	}

	index := char - 'a'
	child := node.children[index]

	if child == nil {
		return
	}

	board[row][col] = '#'

	if child.word != "" {
		*result = append(*result, child.word)
		child.word = ""
	}

	rows := len(board)
	cols := len(board[0])

	// Up
	if row > 0 {
		s.dfs(board, row-1, col, child, result)
	}

	// Down
	if row+1 < rows {
		s.dfs(board, row+1, col, child, result)
	}

	// Left
	if col > 0 {
		s.dfs(board, row, col-1, child, result)
	}

	// Right
	if col+1 < cols {
		s.dfs(board, row, col+1, child, result)
	}

	// Restore original character
	board[row][col] = char
}

func (s *Solution) findWords(
	board [][]byte,
	words []string,
) []string {
	if len(board) == 0 || len(board[0]) == 0 {
		return []string{}
	}

	root := &TrieNode{}

	// Build Trie
	for _, word := range words {
		node := root

		for i := 0; i < len(word); i++ {
			index := word[i] - 'a'

			if node.children[index] == nil {
				node.children[index] = &TrieNode{}
			}

			node = node.children[index]
		}

		node.word = word
	}

	result := []string{}

	rows := len(board)
	cols := len(board[0])

	// Start DFS from every cell
	for row := 0; row < rows; row++ {
		for col := 0; col < cols; col++ {
			s.dfs(board, row, col, root, &result)
		}
	}

	return result
}

func main() {
	board := [][]byte{
		{'o', 'a', 'a', 'n'},
		{'e', 't', 'a', 'e'},
		{'i', 'h', 'k', 'r'},
		{'i', 'f', 'l', 'v'},
	}

	words := []string{"oath", "pea", "eat", "rain"}

	solution := Solution{}

	result := solution.findWords(board, words)

	fmt.Println("Found words:", result)
}
