/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */


// Total depth = depth of left + depth of right

func diameterOfBinaryTree(root *TreeNode) int {

	diameter :=0

	var height func(node *TreeNode) int

	height = func (node *TreeNode) int{
		if node == nil{
			return 0
		}

		left := height(node.Left)
		right := height(node.Right)

		if left+right > diameter{
			diameter = left+right
		}
		return 1+max(left,right)
	}
    height(root)
	return diameter
}

func max(a,b int) int{
	if a>b{
		return a
	}
	return b
}
