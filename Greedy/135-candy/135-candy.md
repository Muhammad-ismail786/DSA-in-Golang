
# 135. Candy

## Intuition

We need to distribute candies to children based on their ratings while following two rules:

1. Every child must receive at least one candy.
2. A child with a higher rating than their neighbor must receive more candies.

We need to find the minimum total number of candies.

We can solve this problem using a Two-Pass Greedy Algorithm.

## Approach

1. Initialize a `candies` array with `1` for every child.
2. **Left to Right:** If the current child's rating is greater than the previous child's rating, give the current child one more candy than the previous child.
3. **Right to Left:** If the current child's rating is greater than the next child's rating, update the candies using a comparison to preserve the previous assignment.
4. Calculate and return the total number of candies.

## Complexity

- Time complexity:
  $$O(n)$$

- Space complexity:
  $$O(n)$$

## Code

```go
func candy(ratings []int) int {
    n := len(ratings)

    candies := make([]int, n)

    for i := range candies {
        candies[i] = 1
    }

    // First pass: Left to Right
    for i := 1; i < n; i++ {
        if ratings[i] > ratings[i-1] {
            candies[i] = candies[i-1] + 1
        }
    }

    // Second pass: Right to Left
    for i := n - 2; i >= 0; i-- {
        if ratings[i] > ratings[i+1] {
            if candies[i] < candies[i+1]+1 {
                candies[i] = candies[i+1] + 1
            }
        }
    }

    total := 0

    for _, c := range candies {
        total += c
    }

    return total
}
```
