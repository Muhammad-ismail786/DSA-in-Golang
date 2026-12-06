# 76. Minimum Window Substring

## Intuition

We need to find the smallest substring in `s` that contains all characters of `t`, including duplicate characters.

We can solve this problem using the **Sliding Window** technique with two pointers (`left` and `right`).

## Approach

1. Create a frequency array of size 128 to store character frequencies of `t`.
2. Initialize two pointers, `left` and `right`, to maintain the current window.
3. Expand the window by moving `right` and decrease the frequency of the current character.
4. If the current character is required, decrease `required`.
5. When `required == 0`, the current window contains all characters of `t`.
6. Move `left` forward to shrink the window and find the smallest valid substring.
7. Update the minimum window whenever a smaller valid substring is found.
8. Return the minimum substring. If no valid window exists, return an empty string.

## Complexity

- **Time Complexity:** \(O(m+n)\)
  - `m` is the length of `s`.
  - `n` is the length of `t`.
  - Both pointers traverse the string at most once.

- **Space Complexity:** \(O(1)\)
  - We use a fixed-size frequency array of 128 characters.

---

## Go — LeetCode Solution

```go
func minWindow(s string, t string) string {
    if len(s) < len(t) {
        return ""
    }

    freq := make([]int, 128)

    for i := 0; i < len(t); i++ {
        freq[t[i]]++
    }

    left := 0
    required := len(t)

    minLength := len(s) + 1
    start := 0

    for right := 0; right < len(s); right++ {
        if freq[s[right]] > 0 {
            required--
        }

        freq[s[right]]--

        for required == 0 {
            windowLength := right - left + 1

            if windowLength < minLength {
                minLength = windowLength
                start = left
            }

            freq[s[left]]++

            if freq[s[left]] > 0 {
                required++
            }

            left++
        }
    }

    if minLength == len(s)+1 {
        return ""
    }

    return s[start : start+minLength]
}
```

## Example

**Input:**

```text
s = "ADOBECODEBANC"
t = "ABC"
```

**Output:**

```text
"BANC"
```

**Explanation:**

The smallest substring containing all characters `A`, `B`, and `C` is `"BANC"`.

---

**Technique:** Sliding Window + Two Pointers + Frequency Array
