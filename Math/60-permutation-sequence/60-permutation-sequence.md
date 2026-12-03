
# 60. Permutation Sequence

**Difficulty:** Hard

**Topics:** Math, Combinatorics

**Language:** Go (Golang)

## Intuition

Instead of generating all possible permutations, we directly find the kth permutation using factorial mathematics.

Each position has a fixed number of possible permutations. We use factorial to determine which number should be selected at each position.

## Approach

1. Create a slice containing numbers from 1 to n.
2. Calculate the factorial of (n-1).
3. Convert k into zero-based indexing by subtracting 1.
4. Divide k by factorial to find the index of the next digit.
5. Convert the selected number into a string and add it to the answer.
6. Remove the selected number from the slice.
7. Update k using the modulo operator.
8. Divide factorial by the remaining slice length.
9. Repeat until all numbers are selected.

## Complexity

- **Time Complexity:** O(n²) — Removing elements from a slice requires shifting elements.
- **Space Complexity:** O(n) — We use a slice to store numbers and a string for the result.

## Example

**Input:**
```text
n = 3, k = 3
```

**Output:**
```text
"213"
```

## Code

```go
func getPermutation(n int, k int) string {

    nums := make([]int, 0, n)
    fact := 1

    for i := 1; i < n; i++ {
        fact *= i
        nums = append(nums, i)
    }

    nums = append(nums, n)

    k--

    ans := ""

    for len(nums) > 0 {

        index := k / fact

        ans += strconv.Itoa(nums[index])

        nums = append(nums[:index], nums[index+1:]...)

        if len(nums) == 0 {
            break
        }

        k %= fact

        fact /= len(nums)
    }

    return ans
}
```
