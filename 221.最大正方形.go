/*
 * @lc app=leetcode.cn id=221 lang=golang
 *
 * [221] 最大正方形
 */
package main

// @lc code=start
func maximalSquare(matrix [][]byte) int {
	n, m := len(matrix), len(matrix[0])
	maxSquareStore := make([]int, n*m)
	/*
		maxSquare[i][j] store the max square edge length which right-bottom corner locates at [i, j]
		maxSquare[i][j] =
			if matrix[i][j] == '0'
				then 0
			else
				min(maxSquare[i-1][j], maxSquare[i][j-1], maxSquare[i-1][j-1]) + 1
	*/
	maxSquare := make([][]int, n)
	for i := 0; i < n; i++ {
		maxSquare[i] = maxSquareStore[i*m : (i+1)*m]
	}
	for i := 0; i < m; i++ {
		if matrix[0][i] == '1' {
			maxSquare[0][i] = 1
		}
	}
	for i := 0; i < n; i++ {
		if matrix[i][0] == '1' {
			maxSquare[i][0] = 1
		}
	}
	for i := 1; i < n; i++ {
		for j := 1; j < m; j++ {
			if matrix[i][j] == '1' {
				maxSquare[i][j] = min(maxSquare[i-1][j], maxSquare[i][j-1], maxSquare[i-1][j-1]) + 1
			}
		}
	}
	maxSquareEdge := int(0)
	for i := 0; i < n; i++ {
		for j := 0; j < m; j++ {
			if maxSquare[i][j] > maxSquareEdge {
				maxSquareEdge = maxSquare[i][j]
			}
		}
	}
	return int(maxSquareEdge) * int(maxSquareEdge)
}

// @lc code=end
