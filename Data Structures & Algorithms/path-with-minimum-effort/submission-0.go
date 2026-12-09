type Cell struct {
    row    int
    col    int
    effort int
}

type PriorityQueue struct {
	data []Cell
} 

func (pq *PriorityQueue) siftDown(i int) {
	for i < len(pq.data) {
		left := 2 * i + 1
		right := 2 * i + 2 

		if left >= len(pq.data) {
			return 
		}

		smallest := left 

		if right < len(pq.data) && pq.data[right].effort < pq.data[smallest].effort {
			smallest = right 
		}

		if pq.data[i].effort <= pq.data[smallest].effort {
			break 
		}

		pq.data[i], pq.data[smallest] = pq.data[smallest], pq.data[i]
		i = smallest
	}
}

func (pq *PriorityQueue) Push(c Cell) {
	pq.data = append(pq.data, c)

	i := len(pq.data)-1

	for i > 0 {
		parent := (i - 1) / 2 

		if pq.data[parent].effort <= pq.data[i].effort {
			break 
		}

		pq.data[i], pq.data[parent] = pq.data[parent], pq.data[i]
		i = parent
	}
}

func (pq *PriorityQueue) Pop() Cell {
	if len(pq.data) == 0 {
		return Cell{}
	}

	minVal := pq.data[0]

	pq.data[0] = pq.data[len(pq.data)-1]
	pq.data = pq.data[:len(pq.data)-1]

	pq.siftDown(0)

	return minVal
}

func minimumEffortPath(heights [][]int) int {
	if len(heights) == 0 {
		return 0
	}
	
	rows := len(heights)
	cols := len(heights[0])

	dist := make([][]int, rows)
	for i := range dist {
		dist[i] = make([]int, cols)
		for j := range dist[i] {
			dist[i][j] = math.MaxInt
		}
	}

	dist[0][0] = 0

	pq := PriorityQueue{}
	pq.Push(Cell{
		row:    0,
		col:    0,
		effort: 0,
	})

	directions := [][]int{{0,1}, {1,0}, {-1,0}, {0,-1}}

	minEffort := 0 
	for len(pq.data) > 0 {
		curr := pq.Pop()

		if curr.effort > dist[curr.row][curr.col] {
			continue
		}

		if curr.row == rows-1 && curr.col == cols-1 {
			return curr.effort
		}

		for _, dir := range directions {
			row, col := curr.row, curr.col
			nr := row + dir[0]
			nc := col + dir[1]

			if nr < 0 || nr >= rows || nc < 0 || nc >= cols {
				continue
			}

			newEffort := max(curr.effort, abs(heights[nr][nc]-heights[row][col]))
			if newEffort < dist[nr][nc] {
				dist[nr][nc] = newEffort

				pq.Push(Cell{
					row:    nr,
					col:    nc,
					effort: newEffort,
				})
			}
		}
	}

	return minEffort
}

func abs(x int) int {
	if x < 0 {
		return -1 * x 
	}

	return x 
}
