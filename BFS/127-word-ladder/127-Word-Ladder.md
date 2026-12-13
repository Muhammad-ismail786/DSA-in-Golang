# LeetCode 127: Word Ladder (Golang)

## Intuition

We need to find the shortest transformation sequence from `beginWord` to `endWord`.

We can use **Breadth-First Search (BFS)** because BFS explores all possible transformations level by level and guarantees the shortest path in an unweighted graph.

Each word represents a node, and two words are connected if they differ by exactly one character.

## Approach

1. Store all dictionary words in a `map` for fast lookup.
2. Check if `endWord` exists in the dictionary. If not, return `0`.
3. Initialize a queue with `beginWord` and step count `1`.
4. Use a `visited` map to avoid processing the same word multiple times.
5. For each word:
   - Change each character from `'a'` to `'z'`.
   - Generate a new word.
   - Check whether the new word exists in the dictionary and has not been visited.
   - If valid, add it to the queue with `steps + 1`.
6. If the current word equals `endWord`, return the number of steps.
7. If no transformation is possible, return `0`.

## Complexity

- Time complexity: \(O(N \times L^2 \times 26)\)

- Space complexity: \(O(N \times L)\)

Where:
- `N` = Number of words in `wordList`.
- `L` = Length of each word.
- `26` = Number of lowercase English letters.

Note: Creating a byte slice and converting it back to a string takes \(O(L)\) time for each generated word.

## Code

```go
func ladderLength(beginWord string, endWord string, wordList []string) int {
    type QueueItem struct {
        word  string
        steps int
    }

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
        }
    }

    return 0
}
```
