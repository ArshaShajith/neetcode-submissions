/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func isSubtree(root *TreeNode, subRoot *TreeNode) bool {
    
	if subRoot== nil{
		return true
	}

	if root==nil{
		return false
	}

	if isSametree(root, subRoot){
		return true
	}

	return isSubtree(root.Left,subRoot)||isSubtree(root.Right,subRoot)
}

func isSametree(p *TreeNode, q *TreeNode) bool {
	if p==nil && q==nil{
		return true
	}

	if p==nil || q==nil{
		return false
	}

	if p.Val != q.Val{
		return false
	}

	return isSametree(p.Left,q.Left)&&isSametree(p.Right,q.Right)
}