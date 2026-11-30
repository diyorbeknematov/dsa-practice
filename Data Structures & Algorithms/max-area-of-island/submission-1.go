func maxAreaOfIsland(grid [][]int) int {
	if len(grid) == 0 {
		return 0
	}

	n, m := len(grid), len(grid[0])
    maxArea := 0 

	var bfs func(r, c int) int

	bfs = func(r, c int) int {
		queue := [][]int{{r, c}}
		directions := [][]int{
			{0, -1},
			{0, 1},
			{-1, 0},
			{1, 0},
		}

		grid[r][c] = 0
		area := 1

		for len(queue) > 0 {
			node := queue[0]
			queue = queue[1:]

			for _, dir := range directions {
				newRow := node[0] + dir[0]
				newCol := node[1] + dir[1]

				if newRow < 0 || newRow >= n ||
					newCol < 0 || newCol >= m ||
					grid[newRow][newCol] == 0 {
					continue
				}

				grid[newRow][newCol] = 0
				area++

				queue = append(queue, []int{newRow, newCol})
			}
		}

		return area
	}

	for i := 0; i < n; i ++ {
		for j := 0; j < m; j ++ {
			if grid[i][j] == 1 {
				maxArea = max(maxArea, bfs(i, j))
			}
		}
	}

	return maxArea 
}
