/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func buildTree(preorder []int, inorder []int) *TreeNode {
    inorderMap := make(map[int]int)

	for i, val:= range inorder{
		inorderMap[val]=i
	}

	preindex := 0

	var helper func(left, right int) *TreeNode

	helper = func(left, right int) *TreeNode{
		if left>right{
			return nil
		}

		rootVal := preorder[preindex]

		root := &TreeNode{ Val: rootVal}

		preindex++
		mid := inorderMap[rootVal]

		root.Left = helper(left,mid-1)
		root.Right = helper(mid+1, right)
		return root
	}

	return helper(0, len(inorder)-1)
}

// 1. Pick the root from preorder.
// 2. Find that root in inorder.
// 3. Divide inorder into left and right subtrees.