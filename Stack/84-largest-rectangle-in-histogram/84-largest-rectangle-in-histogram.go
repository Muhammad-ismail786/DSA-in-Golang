package main

import "fmt"

func largestRectangleArea(heights []int) int {
	stack := []int{}
	n := len(heights)
	maxArea := 0

	for i := 0; i <= n; i++ {

		currentHeight := 0
		if i < n {
			currentHeight = heights[i]
		}

		for len(stack) > 0 && heights[stack[len(stack)-1]] > currentHeight {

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

func main() {
	heights := []int{2, 1, 5, 6, 2, 3}

	result := largestRectangleArea(heights)

	fmt.Println("Largest Rectangle Area:", result)
}
