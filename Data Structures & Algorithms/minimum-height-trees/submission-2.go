func findMinHeightTrees(n int, edges [][]int) []int {
	if n == 1 {
		return []int{0}
	}

	graph := make([][]int, n)
	degree := make([]int, n)

	for _, e := range edges {
		graph[e[0]] = append(graph[e[0]], e[1])
		graph[e[1]] = append(graph[e[1]], e[0])
		degree[e[0]]++
		degree[e[1]]++
	}

	queue := []int{}
	for i := 0; i < n; i++ {
		if degree[i] == 1 {
			queue = append(queue, i)
		}
	}

	remaining := n
	for remaining > 2 {
		size := len(queue)
		remaining -= size

		for i := 0; i < size; i++ {
			node := queue[0]
			queue = queue[1:]

			for _, nei := range graph[node] {
				degree[nei]--
				if degree[nei] == 1 {
					queue = append(queue, nei)
				}
			}
		}
	}

	return queue
}
