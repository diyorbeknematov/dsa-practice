func numIslands(grid [][]byte) int {
	n := len(grid)
	m := len(grid[0])
	var dfs func(int, int)

	dfs = func(r, c int) {
		if r < 0 || c < 0 || 
			r >= n || c >= m || grid[r][c] == '0' {
			return 
		}

		grid[r][c] = '0'

		dfs(r, c+1) 
		dfs(r+1, c)
		dfs(r, c-1)
		dfs(r-1, c)
	}

	cntIsland := 0 

	for i := 0; i < n; i ++ {
		for j := 0; j < m;  j++ {
			if grid[i][j] == '1' {
				dfs(i, j)
				cntIsland++
			}
		}
	}

	return cntIsland
}
