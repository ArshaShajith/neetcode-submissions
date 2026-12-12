/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func goodNodes(root *TreeNode) int {

	var dfs func(node *TreeNode, matchSoFar int) int

	dfs = func (node *TreeNode, matchSoFar int) int{
		if node==nil{
			return 0
		}

		count := 0

		if node.Val>=matchSoFar{
			count=1
			matchSoFar= node.Val
		}

		count+=dfs(node.Left, matchSoFar)
		count+= dfs(node.Right, matchSoFar)
		return count
	}
    
	return dfs(root, root.Val)
}
