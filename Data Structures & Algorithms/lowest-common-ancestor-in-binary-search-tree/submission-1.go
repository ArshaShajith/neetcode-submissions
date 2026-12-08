/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func lowestCommonAncestor(root *TreeNode, p *TreeNode, q *TreeNode) *TreeNode {

	if root == nil{
		return nil
	}
    
	if root==p || root == q {
		return root
	}

	n := root

	for n!=nil{
		if p.Val<n.Val && q.Val<n.Val{
			n=n.Left
		} else if p.Val>n.Val && q.Val>n.Val{
			n=n.Right
		} else{
			return n
		}
	}
	return nil
}
