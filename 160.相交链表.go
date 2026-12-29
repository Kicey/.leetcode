/*
 * @lc app=leetcode.cn id=160 lang=golang
 *
 * [160] 相交链表
 */

// @lc code=start
package main

// Definition for singly-linked list.
type ListNode struct {
	Val  int
	Next *ListNode
}

func getIntersectionNode(headA, headB *ListNode) *ListNode {
	aNodes := map[*ListNode]struct{}{}
	curNode := headA
	for curNode != nil {
		aNodes[curNode] = struct{}{}
		curNode = curNode.Next
	}
	curNode = headB
	for curNode != nil {
		if _, ok := aNodes[curNode]; ok {
			return curNode
		}
		curNode = curNode.Next
	}
	return nil
}

// @lc code=end
