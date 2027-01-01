/*
 * @lc app=leetcode.cn id=278 lang=golang
 *
 * [278] 第一个错误的版本
 */
package main

// @lc code=start
/**
 * Forward declaration of isBadVersion API.
 * @param   version   your guess about first bad version
 * @return 	 	      true if current version is bad
 *			          false if current version is good
 */
func isBadVersion(version int) bool

func firstBadVersion(n int) int {
	// range (l, u] covers mistaken versions
	l, u := 0, n
	for l+1 < u {
		m := (l + u) / 2
		if isBadVersion(m) {
			u = m
		} else {
			l = m
		}
	}
	return u
}

// @lc code=end
