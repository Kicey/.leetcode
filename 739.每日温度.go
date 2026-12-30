/*
 * @lc app=leetcode.cn id=739 lang=golang
 *
 * [739] 每日温度
 */
package main

// @lc code=start
func dailyTemperatures(temperatures []int) []int {
	result := make([]int, len(temperatures))
	earlyTemperatures := map[int]int{
		temperatures[len(temperatures)-1]: len(temperatures) - 1,
	}
	for i := len(temperatures) - 2; i >= 0; i-- {
		temperature := temperatures[i]
		leastIndex := 0x7fffffff
		for j := temperature + 1; j <= 100; j++ {
			if index, ok := earlyTemperatures[j]; ok && index < leastIndex {
				leastIndex = index
			}
		}
		if leastIndex != 0x7fffffff {
			result[i] = leastIndex - i
		}
		earlyTemperatures[temperature] = i
	}
	return result
}

// @lc code=end
