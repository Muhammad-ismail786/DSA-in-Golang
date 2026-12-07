
# 85. Maximal Rectangle

## Intuition

We need to find the largest rectangle containing only 1s in a binary matrix.

We can solve this problem by converting each row into a histogram.

For every row:
- If the current cell is '1', increase its height.
- If the current cell is '0', reset its height to 0.
- Calculate the largest rectangle in the histogram.
- Update the maximum area.

We use a monotonic increasing stack to calculate the largest rectangle in each histogram.

## Approach

1. Check whether the matrix is empty.
2. Create a heights array with the same number of columns.
3. Traverse each row of the matrix.
4. Update histogram heights:
   - For '1', increase the corresponding height.
   - For '0', reset the corresponding height to 0.
5. Use a monotonic increasing stack to calculate the largest rectangle area.
6. Update and return the maximum rectangle area.

### Histogram Calculation

For each histogram:
- Store indexes in an increasing monotonic stack.
- When the current height is smaller than the height at the stack's top, pop the index.
- Calculate the rectangle width and area.
- Update the maximum area.

We use an extra iteration with height 0 to process all remaining stack elements.

## Complexity

- Time complexity: O(rows * cols)
- Space complexity: O(cols)

Where:
- rows = number of rows in the matrix.
- cols = number of columns in the matrix.

## Code

```go
func largestRectangleArea(heights []int) int {
    stack := []int{}
    maxArea := 0
    n := len(heights)

    for i := 0; i <= n; i++ {
        currentHeight := 0

        if i < n {
            currentHeight = heights[i]
        }

        for len(stack) > 0 && heights[stack[len(stack)-1]] > currentHeight {
            height := heights[stack[len(stack)-1]]
            stack = stack[:len(stack)-1]

            width := i

            if len(stack) > 0 {
                width = i - stack[len(stack)-1] - 1
            }

            area := height * width

            if area > maxArea {
                maxArea = area
            }
        }

        stack = append(stack, i)
    }

    return maxArea
}

func maximalRectangle(matrix [][]byte) int {
    if len(matrix) == 0 || len(matrix[0]) == 0 {
        return 0
    }

    rows := len(matrix)
    cols := len(matrix[0])

    heights := make([]int, cols)
    maxArea := 0

    for i := 0; i < rows; i++ {
        for j := 0; j < cols; j++ {
            if matrix[i][j] == '1' {
                heights[j]++
            } else {
                heights[j] = 0
            }
        }

        area := largestRectangleArea(heights)

        if area > maxArea {
            maxArea = area
        }
    }

    return maxArea
}
```

## Example

Input:

```text
matrix = [
  ["1","0","1","0","0"],
  ["1","0","1","1","1"],
  ["1","1","1","1","1"],
  ["1","0","0","1","0"]
]
```

Output:

```text
6
```

## Key Concepts

- Matrix
- Histogram
- Monotonic Stack
- Stack
- Dynamic Height
- Largest Rectangle in Histogram
