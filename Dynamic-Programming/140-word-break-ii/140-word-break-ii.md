
# 140. Word Break II | Backtracking + Memoization | Top-Down Dynamic Programming | Golang

## Intuition

We need to generate all possible sentences by splitting the given string into valid dictionary words.

At every position, we try different prefixes of the string.

If a prefix exists in the dictionary, we recursively solve the remaining substring.

We use memoization to save previously calculated results and avoid solving the same position repeatedly.

## Approach

1. Store all dictionary words in a map for fast lookup.
2. Create a recursive function `solve(start)` to generate valid sentences from the current index.
3. Build a word character by character.
4. Check whether the current word exists in the dictionary.
5. If it exists, recursively find all valid sentences from the remaining substring.
6. Combine the current word with every valid suffix.
7. Store the results in `memo[start]`.
8. Use `visited` to distinguish between an uncomputed position and a position with no valid sentences.
9. Return `solve(0)` to generate all possible sentences.

## Complexity

- Time complexity: Output-sensitive and can be exponential in the length of the string because the number of valid sentences can be exponential.
- Space complexity: O(n) auxiliary recursion and memoization states, excluding the memory required to store generated sentences. The output and memoized sentences can require exponential space.

## Code

```go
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
```
