
# LeetCode 132. Palindrome Partitioning II

**Difficulty:** Hard

**Topic:** Dynamic Programming, String

## Intuition

We need to partition a string into substrings such that every substring is a palindrome.

Our goal is to find the minimum number of cuts required.

We use Dynamic Programming with two structures:

- `palindrome[i][j]`: Stores whether the substring from index `i` to `j` is a palindrome.
- `dp[i]`: Stores the minimum cuts required to partition the substring from index `0` to `i`.

If a substring is a palindrome:
- If it starts at index `0`, no cut is needed.
- Otherwise, we add one cut to the minimum cuts required for the previous substring.

## Approach

1. Create a 2D DP table `palindrome` to check palindrome substrings.
2. Create a 1D DP array `dp` to store minimum cuts.
3. Iterate through the string using two nested loops.
4. Check whether the current substring is a palindrome:
   - First and last characters must be equal.
   - Its length is at most 2, or its inner substring must also be a palindrome.
5. If the substring is a palindrome:
   - If `j == 0`, set `dp[i] = 0`.
   - Otherwise, update `dp[i]` using `dp[j-1] + 1`.
6. Return `dp[n-1]`.

## Complexity

- Time complexity: $$O(n^2)$$
  - Two nested loops are used to check palindrome substrings.

- Space complexity: $$O(n^2)$$
  - A 2D palindrome DP table is used.

## Code

```go
func minCut(s string) int {
    n := len(s)

    palindrome := make([][]bool, n)
    for i := range palindrome {
        palindrome[i] = make([]bool, n)
    }

    dp := make([]int, n)

    for i := 0; i < n; i++ {
        dp[i] = i

        for j := 0; j <= i; j++ {
            if s[j] == s[i] &&
                (i-j <= 2 || palindrome[j+1][i-1]) {

                palindrome[j][i] = true

                if j == 0 {
                    dp[i] = 0
                } else {
                    cuts := dp[j-1] + 1

                    if cuts < dp[i] {
                        dp[i] = cuts
                    }
                }
            }
        }
    }

    return dp[n-1]
}
```

## Example 1

Input:
```text
s = "aab"
```

Output:
```text
1
```

Explanation:

The string can be partitioned as:
```text
["aa", "b"]
```

Only one cut is required.

## Example 2

Input:
```text
s = "a"
```

Output:
```text
0
```

Explanation:

A single character is already a palindrome.

## Example 3

Input:
```text
s = "ab"
```

Output:
```text
1
```

Explanation:

Both characters are separate palindromes, so one cut is required.
```
