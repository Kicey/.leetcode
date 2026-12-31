/*
 * @lc app=leetcode.cn id=1791 lang=golang
 *
 * [1791] 找出星型图的中心节点
 */
package main

// @lc code=start
func findCenter(edges [][]int) int {
	e1u, e1v := edges[0][0], edges[0][1]
	e2u, e2v := edges[1][0], edges[1][1]
	if e1u == e2u || e1u == e2v {
		return e1u
	}
	return e1v
}

// @lc code=end
