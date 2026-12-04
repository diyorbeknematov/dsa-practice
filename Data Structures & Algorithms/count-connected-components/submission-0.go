func countComponents(n int, edges [][]int) int {
    graph := make(map[int][]int)
	for _, ed := range edges {
		graph[ed[0]] = append(graph[ed[0]], ed[1])
		graph[ed[1]] = append(graph[ed[1]], ed[0])
	}

	visited := make(map[int]bool)

	var dfs func(node, parent int)
	dfs = func(node, parent int) {
		if visited[node] {
			return 
		}

		visited[node] = true

		for _, nei := range graph[node] {
			if nei == parent {
				continue
			}

			dfs(nei, node)
		}
	}

	count := 0 
	for i := 0; i < n; i ++ {
		if !visited[i] {
			count++
			dfs(i, -1)
		}
	}

	return count 
}
