type Time struct {
	to int 
	weight int 
}

type PriorityQueue struct {
	data []Time
}

func (pq *PriorityQueue) siftDown(i int) {
	for i < len(pq.data) {
		left := 2 * i + 1
		right := 2 * i + 2 

		if left >= len(pq.data) {
			break 
		}

		smallest := left 
		if right < len(pq.data) && pq.data[right].weight < pq.data[smallest].weight {
			smallest = right
		}

		if pq.data[i].weight <= pq.data[smallest].weight {
			break 
		}

		pq.data[i], pq.data[smallest] = pq.data[smallest], pq.data[i]
		i = smallest 
	}
}

func (pq *PriorityQueue) Push(t Time) {
	pq.data = append(pq.data, t)

	i := len(pq.data)-1

	for i > 0 {
		parent := (i - 1) / 2 

		if pq.data[parent].weight <= pq.data[i].weight {
			break 
		}

		pq.data[parent], pq.data[i] = pq.data[i], pq.data[parent]
		i = parent 
	}
}

func (pq *PriorityQueue) Pop() Time {
	if len(pq.data) == 0 {
		return Time{}
	}

	maxVal := pq.data[0]

	pq.data[0] = pq.data[len(pq.data)-1]
	pq.data = pq.data[:len(pq.data)-1]

	pq.siftDown(0)

	return maxVal 
}

func networkDelayTime(times [][]int, n int, k int) int {
	if n <= 1 {
		return 0 
	}

	graph := make([][]Time, n+1)

	for _, t := range times {
		from := t[0]
		to := t[1]
		weight := t[2]

		graph[from] = append(graph[from], Time{
			to: to,
			weight: weight,
		})
	}

    dist := make([]int, n+1)
	for i := 1; i <= n; i++ {
		dist[i] = math.MaxInt
	}

	dist[k] = 0

	pq := PriorityQueue{}
	pq.Push(Time{
		to:     k,
		weight: 0,
	})

	for len(pq.data) > 0 {
		curr := pq.Pop()

		for _, nei := range graph[curr.to] {
			newDist := curr.weight + nei.weight

			if newDist < dist[nei.to] {
				dist[nei.to] = newDist

				pq.Push(Time{
					to:     nei.to,
					weight: newDist,
				})
			}
		}
	}

	maxTime := 0

	for i := 1; i <= n; i++ {
		if dist[i] == math.MaxInt {
			return -1
		}

		maxTime = max(maxTime, dist[i])
	}

	return maxTime
}
