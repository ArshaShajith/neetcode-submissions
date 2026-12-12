/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func isValidBST(root *TreeNode) bool {

	var bst func (node *TreeNode, min int, max int) bool

	bst = func(node *TreeNode, min, max int) bool{
		
		if node == nil{
			return true
		}

		if node.Val<=min || node.Val>=max{
			return false
		}

		return bst(node.Left, min, node.Val)&&bst(node.Right, node.Val, max)
	}
    
	return bst(root, math.MinInt, math.MaxInt)
}
