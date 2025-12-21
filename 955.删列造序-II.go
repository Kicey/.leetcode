package main

func minDeletionSize(strs []string) int {
	n, m := len(strs), len(strs[0])
	cuts := make([]bool, n)
	result := 0
	for i := 0; i < m; i++ {
		delete := false
		for j := 1; j < n; j++ {
			if strs[j][i] < strs[j-1][i] && !cuts[j-1] {
				// Delete this column
				delete = true
				result++
				break
			}
		}
		if !delete {
			for j := 1; j < n; j++ {
				if strs[j][i] > strs[j-1][i] {
					cuts[j-1] = true
				}
			}
		}
	}
	return result
}
