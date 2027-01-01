/*
 * @lc app=leetcode.cn id=1796 lang=golang
 *
 * [1796] 字符串中第二大的数字
 */
package main

// @lc code=start
func secondHighest(s string) int {
	numbers := [10]bool{}
	for _, c := range s {
		if c >= '0' && c <= '9' {
			index := c - '0'
			numbers[index] = true
		}
	}
	oneRecorded := false
	for i := 9; i > -1; i-- {
		exist := numbers[i]
		if exist {
			if oneRecorded {
				return i
			} else {
				oneRecorded = true
			}
		}
	}
	return -1
}

// @lc code=end
