/*
 * @lc app=leetcode.cn id=234 lang=golang
 *
 * [234] 回文链表
 */
package main

// @lc code=start

// Definition for singly-linked list.
type ListNode struct {
	Val  int
	Next *ListNode
}

func isPalindrome(head *ListNode) bool {
	_, isPalindrome := recursiveCheck(head, head)
	return isPalindrome
}

func recursiveCheck(left, right *ListNode) (*ListNode, bool) {
	if right.Next == nil {
		return left.Next, left.Val == right.Val
	}
	targetNode, isPalindrome := recursiveCheck(left, right.Next)
	return targetNode.Next, isPalindrome && targetNode.Val == right.Val
}

// @lc code=end
