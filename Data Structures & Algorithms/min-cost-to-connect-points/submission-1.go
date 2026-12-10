type Edge struct {
    to     int
    weight int
}


type MinHeap []Edge 

func (h MinHeap) Len() int {
    return len(h)
}

func (h MinHeap) Less(i, j int) bool {
    return h[i].weight < h[j].weight
}

func (h MinHeap) Swap(i, j int) {
    h[i], h[j] = h[j], h[i]
}

func (h *MinHeap) Push(x any) {
    *h = append(*h, x.(Edge))
}

func (h *MinHeap) Pop() any {
    old := *h
    n := len(old)

    item := old[n-1]
    *h = old[:n-1]

    return item
}


func minCostConnectPoints(points [][]int) int {
	if len(points) <= 1 {
		return 0
	}

	n := len(points)
    adj := make([][]Edge, n)

	for i := 0; i < n; i++ {
		for j := i + 1; j < n; j++ {
			w := manhattanDist(points[i], points[j])

			adj[i] = append(adj[i], Edge{
				to: j,
				weight: w,
			})

			adj[j] = append(adj[j], Edge{
				to: i,
				weight: w,
			})
		}
	}

	visited := make([]bool, n)
	visited[0] = true

	pq := &MinHeap{}
	heap.Init(pq)
	for _, edge := range adj[0] {
		heap.Push(pq, edge)
	}

	minCost := 0  
	usedVertices := 0 

	for pq.Len() > 0 && usedVertices != n {
		node := heap.Pop(pq).(Edge)

		if visited[node.to] {
			continue
		}
		
		visited[node.to] = true
		minCost += node.weight
		usedVertices++

		for _, edge := range adj[node.to] {
			if visited[edge.to] {
				continue
			}

			heap.Push(pq, edge)
		}
	}

	return minCost
}

func manhattanDist(x, y []int) int {
	return abs(x[0]-y[0]) + abs(x[1]-y[1])
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
