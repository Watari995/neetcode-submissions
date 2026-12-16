/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func kthSmallest(root *TreeNode, k int) int {
	count, answer := 0, 0
	var dfs func(node *TreeNode) 
	dfs = func(node *TreeNode) {
		if node == nil || count > k {
			return
		}
		dfs(node.Left)
		count++
		if count == k {
			answer = node.Val
			return
		}
		dfs(node.Right)
	}
	dfs(root)
	return answer
}
