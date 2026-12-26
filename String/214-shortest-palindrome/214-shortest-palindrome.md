
# 214. Shortest Palindrome | KMP Algorithm | Golang

## Intuition

The goal is to convert the given string into the shortest possible palindrome by adding characters only at the beginning.

We can use the KMP (Knuth-Morris-Pratt) algorithm to efficiently find the longest palindromic prefix.

By reversing the original string and combining it with the original string using a separator (`#`), we can calculate the LPS (Longest Prefix Suffix) array.

The last value of the LPS array gives us the length of the longest palindromic prefix.

We reverse the remaining characters and prepend them to the original string to obtain the shortest palindrome.

## Approach

1. Create a reversed copy of the original string.
2. Build a combined string using `s + "#" + reverse(s)`.
3. Initialize an LPS array with zeros.
4. Calculate the LPS array using the KMP algorithm.
5. Get the longest palindromic prefix length from the last element of the LPS array.
6. Extract the remaining characters from the original string.
7. Reverse the remaining characters.
8. Prepend them to the original string and return the result.

## Complexity

- **Time complexity:** O(n) — Reversing the string, constructing the combined string, calculating the LPS array, and building the result take linear time.

- **Space complexity:** O(n) — The reversed string, combined string, and LPS array require linear extra space.

## Code

```go
func shortestPalindrome(s string) string {
    rev := []byte(s)

    for i, j := 0, len(rev)-1; i < j; i, j = i+1, j-1 {
        rev[i], rev[j] = rev[j], rev[i]
    }

    combined := s + "#" + string(rev)

    lps := make([]int, len(combined))

    length := 0

    for i := 1; i < len(combined); {
        if combined[i] == combined[length] {
            length++
            lps[i] = length
            i++
        } else {
            if length != 0 {
                length = lps[length-1]
            } else {
                lps[i] = 0
                i++
            }
        }
    }

    longestPalindrome := lps[len(lps)-1]

    remaining := []byte(s[longestPalindrome:])

    for i, j := 0, len(remaining)-1; i < j; i, j = i+1, j-1 {
        remaining[i], remaining[j] = remaining[j], remaining[i]
    }

    return string(remaining) + s
}
```
