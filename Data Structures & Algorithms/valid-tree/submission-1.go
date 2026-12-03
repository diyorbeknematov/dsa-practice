func validTree(n int, edges [][]int) bool {
    graph := make(map[int][]int)

	for _, edge := range edges {
		graph[edge[0]] = append(graph[edge[0]], edge[1])
		graph[edge[1]] = append(graph[edge[1]], edge[0])
	}

	state := make([]int, n)
	var numOfN int 
	var dfs func(node, parent int) bool
	dfs = func(node, parent int) bool {
		if state[node] == 1 {
			return false 
		}

		if state[node] == 2 {
			return true
		}

		numOfN ++
		state[node] = 1 

		for _, adj := range graph[node] {
			if adj == parent {
				continue
			}

			if !dfs(adj, node) {
				return false 
			}
		}

		state[node] = 2 
		return true
	}

	for i := 0; i < n; i ++ {
		numOfN = 0 
		if !dfs(i, -1) {
			return false
		}

		if numOfN == n {
			return true
		}
	}

	return false
}
