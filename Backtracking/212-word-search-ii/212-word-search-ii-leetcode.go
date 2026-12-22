
type TrieNode struct {
	children [26]*TrieNode
	word     string
}

func dfs(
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

	if row > 0 {
		dfs(board, row-1, col, child, result)
	}

	if row+1 < rows {
		dfs(board, row+1, col, child, result)
	}

	if col > 0 {
		dfs(board, row, col-1, child, result)
	}

	if col+1 < cols {
		dfs(board, row, col+1, child, result)
	}

	board[row][col] = char
}

func findWords(board [][]byte, words []string) []string {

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

	for row := 0; row < rows; row++ {
		for col := 0; col < cols; col++ {
			dfs(board, row, col, root, &result)
		}
	}

	return result
}
