
# Intuition

We need to find all shortest transformation sequences from `beginWord` to `endWord`.

Each transformation can change only one character, and the resulting word must exist in `wordList`.

We use BFS (Breadth-First Search) to find the shortest paths because BFS explores words level by level.

To find all shortest paths, we store all possible parent words of each word in a map.

After BFS, we use DFS (Depth-First Search) with backtracking to generate all shortest transformation sequences.

# Approach

1. Store all words from `wordList` in a map for fast lookup.

2. If `endWord` does not exist in the dictionary, return an empty result.

3. Start BFS using a queue, beginning with `beginWord`.

4. Generate neighboring words by changing one character at a time from `'a'` to `'z'`.

5. If a generated word exists in the dictionary and has not been visited in a previous level:
   - Store the current word as its parent.
   - Add the generated word to `levelVisited`.
   - Add it to the queue only once per level.

6. After processing the complete BFS level, mark all words in `levelVisited` as visited. This allows us to save all possible parents from the same level.

7. Stop BFS after completely processing the level in which `endWord` is found.

8. Use DFS to move backward from `endWord` to `beginWord` through the stored parents.

9. Reverse each generated path and add it to the final answer.

# Complexity

- Time complexity:
  - BFS: `O(N * 26 * L^2)`
  - DFS: `O(P * D)`
  - Total: `O(N * 26 * L^2 + P * D)`

- Space complexity:
  - Auxiliary space: `O(N * L + E + D)`
  - Output space: `O(P * D)`

Where:
- `N` = Number of words in the dictionary.
- `L` = Length of each word.
- `E` = Number of parent relationships.
- `P` = Number of shortest transformation sequences.
- `D` = Length of a shortest transformation sequence.

# Code

```go
package main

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
```
