type Flight struct {
	to int 
	cost int
	flights int
}

type MinHeap []Flight 
func (h *MinHeap) Len() int { return len(*h) }

func (h *MinHeap) Swap(i, j int) { 
	(*h)[i], (*h)[j] = (*h)[j], (*h)[i] 
}

func (h *MinHeap) Less(i, j int) bool {
    return (*h)[i].cost < (*h)[j].cost
}
func (h *MinHeap) Push(x any) { 
	(*h) = append((*h), x.(Flight)) 
}

func (h *MinHeap) Pop() any {
	old := *h
	n := len(old)
	item := old[n-1]
	*h = old[:n-1]
	return item 
}

func findCheapestPrice(n int, flights [][]int, src int, dst int, k int) int {
    graph := make(map[int][]Flight)

	for _, f := range flights {
		from, to, price := f[0], f[1], f[2]
		graph[from] = append(graph[from], Flight{
			to: to,
			cost: price,
		})
	}

	dist := make([][]int, n)

	for i := range dist {
		dist[i] = make([]int, k+2)
		for j := 0; j < k+2; j ++ {
			dist[i][j] = math.MaxInt
		}
	}

	dist[src][0] = 0 

	pq := &MinHeap{}
	heap.Init(pq)
	heap.Push(pq, Flight{
		to: src,
		cost: 0, 
		flights: 0,
	})

	for pq.Len() > 0 {
		curr := heap.Pop(pq).(Flight)
		if curr.to == dst {
			return curr.cost 
		}

		if curr.cost > dist[curr.to][curr.flights] {
			continue
		}

		if curr.flights == k + 1 {
			continue
		}

		for _, nei := range graph[curr.to] {
			newCost := curr.cost + nei.cost 
			newFlights := curr.flights + 1

			if newCost < dist[nei.to][newFlights] {
				dist[nei.to][newFlights] = newCost

				heap.Push(pq, Flight{
					to: nei.to,
					cost: newCost,
					flights: newFlights,
				})
			}
		}
	}

	return -1
}
