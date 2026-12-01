type Cell struct {
	row int 
	col int 
	dist int 
}

const INF = 2147483647

func islandsAndTreasure(grid [][]int) {
	if len(grid) == 0 {
		return 
	}
	m := len(grid)
	n := len(grid[0])
	queue := []Cell{}

	for i := 0; i < m; i ++ {
		for j := 0; j < n; j ++ {
			if grid[i][j] == 0 {
				queue = append(queue, Cell{
					row: i,
					col: j,
					dist: 0,
				})
			}
		}
	}

	directions := [][]int{{1,0}, {0,1}, {0,-1}, {-1,0}}

	for len(queue) > 0 {
		c := queue[0]
		queue = queue[1:]

		for _, dir := range directions{
			newRow := c.row + dir[0]
			newCol := c.col + dir[1]

			if newRow < 0 || newRow >= m ||
				newCol < 0 || newCol >= n {
				continue
			}

			if grid[newRow][newCol] == INF {
				grid[newRow][newCol] = c.dist + 1
				queue = append(queue, Cell{
					row: newRow,
					col: newCol,
					dist: c.dist+1,
				})
			}
		}
	}
}
