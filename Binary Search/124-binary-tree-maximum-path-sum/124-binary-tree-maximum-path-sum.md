# 124. Binary Tree Maximum Path Sum

## Intuition

We need to find the maximum path sum in a binary tree. The path can start and end at any node; it does not need to pass through the root.

We use DFS recursion to calculate the maximum path sum from each node.

Negative path sums are ignored because they decrease the total sum. We use `max(0, value)` to ignore negative contributions.

## Approach

1. Use a recursive function `maxGain()` to calculate the maximum path sum from each node.
2. Calculate the maximum gain from the left subtree.
3. Calculate the maximum gain from the right subtree.
4. Calculate the current path sum using the current node and both subtree gains.
5. Update the global variable `maxSum` if we find a larger path sum.
6. Return the current node value plus the maximum of the left and right gains.

We use `maxSum` to store the maximum path sum found so far.

## Complexity

- Time complexity: O(n) — We visit each node exactly once.
- Space complexity: O(h) — Recursion stack space, where h is the height of the tree. In the worst case, it is O(n).

## Code

```go
/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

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
```
