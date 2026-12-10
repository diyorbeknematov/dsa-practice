func findItinerary(tickets [][]string) []string {
    graph := make(map[string][]string)

	for _, t := range tickets {
		graph[t[0]] = append(graph[t[0]], t[1])
	}

	for a := range graph {
		sort.Sort(sort.Reverse(sort.StringSlice(graph[a])))
	}

	res := make([]string, 0, len(tickets)+1)
	var dfs func(node string) 
		
	dfs = func(node string) {
		for len(graph[node]) > 0 {
			next := graph[node][len(graph[node])-1]
			graph[node] = graph[node][:len(graph[node])-1]
			dfs(next)
		}

		res = append(res, node)
	}
	
	dfs("JFK")

	for i, j := 0, len(res)-1; i < j; i, j = i+1, j-1 {
		res[i], res[j] = res[j], res[i]
	}

	return res
}
