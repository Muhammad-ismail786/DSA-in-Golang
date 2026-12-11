package main

import (
	"fmt"
)

type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

func maxPathSum(root *TreeNode) int {
	maxSum := -1001

	var maxGain func(node *TreeNode) int

	maxGain = func(node *TreeNode) int {
		if node == nil {
			return 0
		}

		left := max(0, maxGain(node.Left))
		right := max(0, maxGain(node.Right))

		currentSum := node.Val + left + right

		maxSum = max(maxSum, currentSum)

		return node.Val + max(left, right)
	}

	maxGain(root)

	return maxSum
}

func main() {
	root := &TreeNode{Val: -10}

	root.Left = &TreeNode{Val: 9}
	root.Right = &TreeNode{Val: 20}

	root.Right.Left = &TreeNode{Val: 15}
	root.Right.Right = &TreeNode{Val: 7}

	fmt.Println("Maximum Path Sum:", maxPathSum(root))
}
