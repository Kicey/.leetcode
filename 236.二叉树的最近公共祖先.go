/*
 * @lc app=leetcode.cn id=236 lang=golang
 *
 * [236] 二叉树的最近公共祖先
 */

// @lc code=start
package main

// Definition for a binary tree node.
type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

func lowestCommonAncestor(root, p, q *TreeNode) *TreeNode {
	var result *TreeNode
	findNode(root, p, q, &result)
	return result
}

func findNode(root, p, q *TreeNode, result **TreeNode) bool {
	if root == nil {
		return false
	}
	if root == p || root == q {
		other := findNode(root.Left, p, q, result) || findNode(root.Right, p, q, result)
		if other {
			*result = root
		}
		return true
	}
	l := findNode(root.Left, p, q, result)
	r := findNode(root.Right, p, q, result)
	if l && r {
		*result = root
	}
	return l || r
}

// @lc code=end
