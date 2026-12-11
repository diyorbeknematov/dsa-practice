type Item struct {
	time int 
	row int 
	col int 
}
type MinHeap []Item 

func (h *MinHeap) Len() int { return len(*h) }
func (h *MinHeap) Less(i, j int) bool { return (*h)[i].time < (*h)[j].time }
func (h *MinHeap) Swap(i, j int) {
	(*h)[i], (*h)[j] = (*h)[j], (*h)[i]
}
func (h *MinHeap) Push(x any) {
	(*h) = append((*h), x.(Item))
}

func (h *MinHeap) Pop() any {
    old := *h
    n := len(old)
    item := old[n-1]
    *h = old[:n-1]
    return item
}

func swimInWater(grid [][]int) int {
    if len(grid) == 0 {
		return 0 
	}

	n := len(grid)
	dist := make([][]int, n)
	for i := 0; i < n; i ++ {
		dist[i] = make([]int, n)
		for j := 0; j < n; j ++ {
			dist[i][j] = math.MaxInt
		}
	}

	dist[0][0] = grid[0][0]

	visited := make([][]bool, n)
	for i := range visited {
		visited[i] = make([]bool, n)
	}	

	directions := [][]int{{0,1}, {1,0}, {-1,0}, {0,-1}}

	pq := &MinHeap{}
	heap.Init(pq)
	heap.Push(pq, Item{ time: grid[0][0], row: 0, col: 0 })

	for pq.Len() > 0 {
		node := heap.Pop(pq).(Item)

		if node.row == n - 1 && node.col == n - 1 {
			return node.time
		}

		if node.time > dist[node.row][node.col] {
			continue
		}

		visited[node.row][node.col] = true

		for _, dir := range directions {
			nr := dir[0]+node.row 
			nc := dir[1]+node.col

			if nr < 0 || nr >= n ||
			   nc < 0 || nc >= n || visited[nr][nc] {
				continue
			}

			new_time := max(node.time, grid[nr][nc])

			if new_time < dist[nr][nc] {
				dist[nr][nc] = new_time 
				heap.Push(pq, Item{
					time: new_time,
					row: nr,
					col: nc,
				})
			}
		}
	}

	return 0
}
