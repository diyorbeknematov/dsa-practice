func validTree(n int, edges [][]int) bool {
    graph := make(map[int][]int)

	for _, edge := range edges {
		graph[edge[0]] = append(graph[edge[0]], edge[1])
		graph[edge[1]] = append(graph[edge[1]], edge[0])
	}

	visit := make([]bool, n)
	var numOfN int 
	var dfs func(node, parent int) bool
	dfs = func(node, parent int) bool {
		if visit[node] {
			return false 
		}

		numOfN ++
		visit[node] = true

		for _, adj := range graph[node] {
			if adj == parent {
				continue
			}

			if !dfs(adj, node) {
				return false 
			}
		}

		return true
	}

	if !dfs(0, -1) {
		return false
	}

	return numOfN == n 
}
