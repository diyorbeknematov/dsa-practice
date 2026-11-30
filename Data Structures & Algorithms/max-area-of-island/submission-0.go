func maxAreaOfIsland(grid [][]int) int {
	if len(grid) == 0 {
		return 0
	}

	n, m := len(grid), len(grid[0])
    maxArea := 0 

	var dfs func(r, c int) int 

	dfs = func(r, c int) int {
		if r < 0 || c < 0 || 
			r >= n || c >= m || grid[r][c] == 0 {
			return 0 
		}

		grid[r][c] = 0 
		area := 1

		area += dfs(r, c+1)
		area += dfs(r+1, c)
		area += dfs(r, c-1)
		area += dfs(r-1, c)

		return area 
	}

	for i := 0; i < n; i ++ {
		for j := 0; j < m; j ++ {
			if grid[i][j] == 1 {
				maxArea = max(maxArea, dfs(i, j))
			}
		}
	}

	return maxArea 
}
