func pacificAtlantic(heights [][]int) [][]int {
	if len(heights) == 0 {
		return [][]int{}
	}

	m, n := len(heights), len(heights[0])

    pacific := make([][]bool, m)
	atlantic := make([][]bool, m)

	for i := 0; i < m; i ++ {
		pacific[i] = make([]bool, n)
		atlantic[i] = make([]bool, n)
	}

	directions := [][]int{{1,0}, {-1,0}, {0,1}, {0,-1}}

	var dfs func(i, j int, visited [][]bool) 
	dfs = func(i, j int, visited [][]bool) {
		if i < 0 || i >= m || 
		   j < 0 || j >= n || visited[i][j] {
			return
		}

		visited[i][j] = true

		for _, dir := range directions {
			newRow := i + dir[0]
			newCol := j + dir[1]

			if newRow >= 0 && newRow < m &&
			  newCol >= 0 && newCol < n &&
			  heights[i][j] <= heights[newRow][newCol] {
				dfs(newRow, newCol, visited)
			}
		}
	}

	// Pacific - Top
	for j := 0; j < n; j++ {
		dfs(0, j, pacific)
	}

	// Pacific - Left
	for i := 0; i < m; i++ {
		dfs(i, 0, pacific)
	}

	// Atlantic - Bottom
	for j := 0; j < n; j++ {
		dfs(m-1, j, atlantic)
	}

	// Atlantic - Right
	for i := 0; i < m; i++ {
		dfs(i, n-1, atlantic)
	}

	res := make([][]int, 0)
	for i := 0; i < m; i++ {
		for j := 0; j < n; j++ {
			if pacific[i][j] && atlantic[i][j] {
				res = append(res, []int{i, j})
			}
		}
	}

	return res
}
