# 87. Scramble String

**Difficulty:** Hard

**Topics:** String, Recursion, Dynamic Programming, Memoization

**Language:** Golang

## Intuition

We need to check whether `s2` can be obtained by recursively splitting and swapping the substrings of `s1`.

We use **Recursion + Memoization (Dynamic Programming)** to solve this problem.

At every possible splitting position, we have two choices:

1. **Without Swapping:** Keep both substrings in their original order.
2. **With Swapping:** Swap the two substrings.

If either possibility produces a valid scramble string, return `true`.

We also use memoization to store previously calculated results and avoid repeated calculations.

## Approach

1. If both strings are equal, return `true`.
2. Check whether both strings have the same length.
3. Compare character frequencies. If they are different, return `false`.
4. Create a memoization key using both strings.
5. If the result already exists in the memoization map, return the stored result.
6. Try every possible splitting position from `1` to `n - 1`.
7. Check both possibilities:
   - Without swapping.
   - With swapping.
8. If either possibility returns `true`, store and return `true`.
9. If no splitting works, store and return `false`.

## Complexity

- **Time complexity:** Approximately \(O(n^4)\), considering recursive states, splitting operations and substring comparisons.
- **Space complexity:** \(O(n^3)\) for memoization and recursion-related storage.

## Code

```go
func isScramble(s1 string, s2 string) bool {

    memo := make(map[string]bool)
    visited := make(map[string]bool)

    var solve func(string, string) bool

    solve = func(a, b string) bool {

        if a == b {
            return true
        }

        if len(a) != len(b) {
            return false
        }

        count := [26]int{}

        for i := 0; i < len(a); i++ {
            count[a[i]-'a']++
            count[b[i]-'a']--
        }

        for _, v := range count {
            if v != 0 {
                return false
            }
        }

        key := a + "#" + b

        if visited[key] {
            return memo[key]
        }

        visited[key] = true

        n := len(a)

        for i := 1; i < n; i++ {

            // Without swapping
            withoutSwap :=
                solve(a[:i], b[:i]) &&
                    solve(a[i:], b[i:])

            if withoutSwap {
                memo[key] = true
                return true
            }

            // With swapping
            withSwap :=
                solve(a[:i], b[n-i:]) &&
                    solve(a[i:], b[:n-i])

            if withSwap {
                memo[key] = true
                return true
            }
        }

        memo[key] = false
        return false
    }

    return solve(s1, s2)
}
```

## Example 1

**Input:**
```text
s1 = "great"
s2 = "rgeat"
```

**Output:**
```text
true
```

## Example 2

**Input:**
```text
s1 = "abcde"
s2 = "caebd"
```

**Output:**
```text
false
```

## Example 3

**Input:**
```text
s1 = "a"
s2 = "a"
```

**Output:**
```text
true
```
