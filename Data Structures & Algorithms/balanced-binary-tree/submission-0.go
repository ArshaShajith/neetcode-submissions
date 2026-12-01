/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func isBalanced(root *TreeNode) bool {

	var height func(node *TreeNode) int

	height = func (node *TreeNode) int{

		if node == nil{
			return 0
		}

		left := height(node.Left)

		if left == -1{
			return -1
		}

		right := height(node.Right)

		if right == -1 {
			return -1
		}

		if left-right > 1 || right-left>1{
			return -1
		}

		return 1+max(left,right)
	}

	return height(root)!=-1
    
}

func max(a,b int) int{
	if a>b{
		return a
	}
	return b
}
