# 174. Dungeon Game | Bottom-Up Dynamic Programming (Golang)

## Intuition

The goal is to find the minimum initial health required for the knight to reach the bottom-right cell without allowing his health to drop below 1.

Instead of calculating the health from the starting cell to the destination, we use Bottom-Up Dynamic Programming and work backward from the princess's cell.

For each cell, we calculate the minimum health required before entering that cell to survive and reach the destination.

We choose the minimum health requirement between moving right and moving down, then subtract the current cell's value.

The knight must always have at least 1 health point, so we use `max(1, ...)`.

## Approach

1. Get the number of rows `m` and columns `n` in the dungeon.
2. Calculate the maximum integer value using `int(^uint(0) >> 1)`.
3. Create a 2D DP slice of size `(m + 1) × (n + 1)` and initialize it with `maxInt`.
4. Set `dp[m][n - 1] = 1` and `dp[m - 1][n] = 1` to handle the destination cell.
5. Traverse the dungeon from bottom-right to top-left using nested loops.
6. For each cell, calculate the minimum required health from the right and bottom neighboring cells.
7. Calculate the required health using:

   `dp[i][j] = max(1, min(dp[i + 1][j], dp[i][j + 1]) - dungeon[i][j])`

8. Return `dp[0][0]`, which represents the minimum initial health required.

## Complexity

- Time complexity: **O(m × n)**

  Each cell in the dungeon is processed exactly once.

- Space complexity: **O(m × n)**

  We use a 2D DP slice of size `(m + 1) × (n + 1)`.

## Code

```go
func calculateMinimumHP(dungeon [][]int) int {
    m := len(dungeon)
    n := len(dungeon[0])

    maxInt := int(^uint(0) >> 1)

    dp := make([][]int, m+1)

    for i := range dp {
        dp[i] = make([]int, n+1)

        for j := range dp[i] {
            dp[i][j] = maxInt
        }
    }

    dp[m][n-1] = 1
    dp[m-1][n] = 1

    for i := m - 1; i >= 0; i-- {
        for j := n - 1; j >= 0; j-- {

            nextHealth := min(dp[i+1][j], dp[i][j+1])

            dp[i][j] = max(1, nextHealth-dungeon[i][j])
        }
    }

    return dp[0][0]
}
```
