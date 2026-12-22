
# 212. Word Search II | Trie-Based DFS with Backtracking (Golang)

## Intuition

Searching for every word separately would repeat a lot of work.

We can use a Trie to store all words and share their common prefixes.

During DFS, we only continue exploring when the current path exists in the Trie. This helps us avoid unnecessary searches.

## Approach

1. Build a Trie using all the given words.
2. Start DFS from every cell of the board.
3. Check whether the current character exists in the Trie.
4. If the character does not exist, stop exploring that path.
5. Mark the current board cell as visited using `#`.
6. If a complete word is found, add it to the result.
7. Clear the stored word to prevent duplicate results.
8. Explore all four directions: up, down, left, and right.
9. Restore the original board character after DFS.

## Complexity

Let:
- `S` = Total number of characters in all words.
- `m` = Number of board rows.
- `n` = Number of board columns.
- `L` = Maximum word length.
- `K` = Total characters in the returned words.

- Time Complexity: `O(S + m * n * 4 * 3^(L-1))`
- Space Complexity: `O(S + L + K)`

## Code

See the Go runnable and LeetCode solution files in this folder.
