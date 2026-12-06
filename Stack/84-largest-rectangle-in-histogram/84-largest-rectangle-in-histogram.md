# 84. Largest Rectangle in Histogram

**Difficulty:** Hard

**Topic:** Stack, Monotonic Stack

**Language:** Golang

## Intuition

We are given an array of histogram bar heights, where each bar has a width of 1.

Our goal is to find the largest rectangular area that can be formed using consecutive bars.

The area of a rectangle is:

`Area = Height * Width`

We can solve this problem efficiently using a Monotonic Increasing Stack.

The stack stores the indexes of bars in increasing order of height. Whenever we encounter a smaller height, we pop taller bars from the stack and calculate the maximum possible rectangle area for each popped bar.

## Approach

1. Create a stack to store the indexes of histogram bars.
2. Iterate through the heights array.
3. If the current height is smaller than the height at the stack's top:
   - Pop the top index.
   - Use its height as the rectangle's height.
   - Calculate the rectangle's width using the current index and the new stack top.
   - Calculate the area and update the maximum area.
4. If the stack becomes empty, the width is the current index.
5. Otherwise, the width is `current index - stack top - 1`.
6. After processing all bars, use an extra height of `0` to remove all remaining indexes from the stack.
7. Return the maximum rectangle area.

## Complexity

- **Time complexity:** O(n)

  Each index is pushed and popped from the stack at most once.

- **Space complexity:** O(n)

  The stack can store up to n indexes.

## Code

```go
func largestRectangleArea(heights []int) int {
    stack := []int{}
    n := len(heights)
    maxArea := 0

    for i := 0; i <= n; i++ {
        currentHeight := 0

        if i < n {
            currentHeight = heights[i]
        }

        for len(stack) > 0 &&
            heights[stack[len(stack)-1]] > currentHeight {

            top := stack[len(stack)-1]
            stack = stack[:len(stack)-1]

            height := heights[top]
            width := 0

            if len(stack) == 0 {
                width = i
            } else {
                width = i - stack[len(stack)-1] - 1
            }

            area := height * width

            if area > maxArea {
                maxArea = area
            }
        }

        if i < n {
            stack = append(stack, i)
        }
    }

    return maxArea
}
```
