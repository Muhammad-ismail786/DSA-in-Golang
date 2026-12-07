package main

import "fmt"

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

func main() {
	matrix1 := [][]byte{
		{'1', '0', '1', '0', '0'},
		{'1', '0', '1', '1', '1'},
		{'1', '1', '1', '1', '1'},
		{'1', '0', '0', '1', '0'},
	}

	matrix2 := [][]byte{
		{'0'},
	}

	matrix3 := [][]byte{
		{'1'},
	}

	fmt.Println("Test Case 1:", maximalRectangle(matrix1))
	fmt.Println("Test Case 2:", maximalRectangle(matrix2))
	fmt.Println("Test Case 3:", maximalRectangle(matrix3))
}
