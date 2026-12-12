/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func isValidBST(root *TreeNode) bool {
	// dfs check the if it's valid
	prev := math.MinInt64
	var dfs func(node *TreeNode) bool 
	dfs = func(node *TreeNode) bool {
		if node == nil {
			return true
		}
		if !dfs(node.Left) {
			return false
		}		
		if node.Val <= prev {
			return false
		}
		prev = node.Val
		return dfs(node.Right)
	}
	return dfs(root)
}
