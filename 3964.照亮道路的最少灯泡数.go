/*
 * @lc app=leetcode.cn id=3964 lang=golang
 *
 * [3964] 照亮道路的最少灯泡数
 */

package main

import "slices"

// @lc code=start
func minLights(lights []int) int {
	type rng struct {
		start int
		end   int
	}
	covered := []rng{}
	for i, v := range lights {
		if v > 0 {
			covered = append(covered, rng{start: i - v, end: i + v})
		}
	}
	if len(covered) == 0 {
		return (len(lights) + 2) / 3
	}
	slices.SortFunc(covered, func(a, b rng) int { return a.start - b.start })
	merged := []rng{}
	curRng := covered[0]
	for j := 1; j < len(covered); j++ {
		nextRng := covered[j]
		if curRng.end < nextRng.start {
			merged = append(merged, curRng)
			curRng = nextRng
		} else {
			curRng.end = max(curRng.end, nextRng.end)
		}
	}
	merged = append(merged, curRng)
	lightNeeded := 0
	if merged[0].start > 0 {
		lightNeeded += (merged[0].start + 2) / 3
	}
	for j := 1; j < len(merged); j++ {
		lightNeeded += (merged[j].start - merged[j-1].end - 1 + 2) / 3
	}
	if merged[len(merged)-1].end < len(lights) {
		lightNeeded += (len(lights) - merged[len(merged)-1].end - 1 + 2) / 3
	}
	return lightNeeded
}

// @lc code=end
