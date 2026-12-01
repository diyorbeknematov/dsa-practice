type pair struct {
	row, col int
}

func orangesRotting(grid [][]int) int {
    if len(grid) == 0 {
		return -1
	}

	m, n := len(grid), len(grid[0])

	queue := []pair{}
	numOfFfruit := 0 

	for i := 0; i < m; i ++ {
		for j := 0; j < n; j ++ {
			if grid[i][j] == 1 {
				numOfFfruit ++
			}

			if grid[i][j] == 2 {
				queue = append(queue, pair{ row: i, col: j })
			}
		}
	}

	numOfMin := 0 
	directions := [][]int{{1,0}, {0,1}, {0,-1}, {-1,0}}

	for len(queue) > 0 {
		qLen := len(queue)
		rotted := false 

		for i := 0; i < qLen; i ++ {
			curr := queue[0]
			queue = queue[1:]

			for _, dir := range directions {
				newRow := dir[0] + curr.row
				newCol := dir[1] + curr.col 

				if newRow < 0 || newRow >= m ||
				newCol < 0 || newCol >= n {
					continue 
				}

				if grid[newRow][newCol] == 1 {
					grid[newRow][newCol] = 2
					queue = append(queue, pair{ row: newRow, col: newCol })
					numOfFfruit--
					rotted = true
				}
			}
		}

		if rotted {
			numOfMin++
		}
	}

	if numOfFfruit != 0 {
		return -1
	}

	return numOfMin 
}
