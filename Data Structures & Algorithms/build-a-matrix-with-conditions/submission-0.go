func buildMatrix(k int, rowConditions [][]int, colConditions [][]int) [][]int {
	rowOrder, ok := topologicalSort(k, rowConditions)
	if !ok {
		return [][]int{}
	}

	colOrder, ok := topologicalSort(k, colConditions)
	if !ok {
		return [][]int{}
	}

	rowPos := make([]int, k+1)
	colPos := make([]int, k+1)

	for i, num := range rowOrder {
		rowPos[num] = i
	}

	for i, num := range colOrder {
		colPos[num] = i
	}

	matrix := make([][]int, k)
	for i := range matrix {
		matrix[i] = make([]int, k)
	}

	for i := 1; i <=k; i ++ {
		matrix[rowPos[i]][colPos[i]] = i
	}

	return matrix
}

func topologicalSort(k int, conditions [][]int) ([]int, bool) {
	adj := make(map[int][]int)
	indegree := make([]int, k+1)

	for _, c := range conditions {
		adj[c[0]] = append(adj[c[0]], c[1])
		indegree[c[1]]++
	}

	q := []int{}

	for i := 1; i <= k; i++ {
		if indegree[i] == 0 {
			q = append(q, i)
		}
	}

	res := []int{}
	for len(q) > 0 {
		node := q[0]
		q = q[1:]
		res = append(res, node)

		for _, nei := range adj[node] {
			indegree[nei]--

			if indegree[nei] == 0 {
				q = append(q, nei)
			}
		}
	}

	if len(res) != k {
		return []int{}, false
	}

	return res, true
}
