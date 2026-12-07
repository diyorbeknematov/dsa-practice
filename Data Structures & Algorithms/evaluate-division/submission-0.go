type Edge struct {
	to string 
	weight float64
}

func calcEquation(equations [][]string, values []float64, queries [][]string) []float64 {
    graph := make(map[string][]Edge)

	for i := 0; i < len(equations); i++ {
		a, b := equations[i][0], equations[i][1]

		graph[a] = append(graph[a], Edge{
			to:     b,
			weight: values[i],
		})

		graph[b] = append(graph[b], Edge{
			to:     a,
			weight: 1 / values[i],
		})
	}

	var dfs func(node, target string, visited map[string]bool) (float64, bool)
	dfs = func(node, target string, visited map[string]bool) (float64, bool) {
		if visited[node] {
			return 0, false
		}

		if node == target {
			return 1.0, true
		}

		visited[node] = true

		for _, nei := range graph[node] {
			div, canReach := dfs(nei.to, target, visited)
			if !canReach {
				continue
			}

			return nei.weight * div, true
		}

		return 0, false
	}

	res := make([]float64, len(queries))
	for i, q := range queries {
		visited := make(map[string]bool)
		start, target := q[0], q[1]
		_, ok1 := graph[start]
		_, ok2 := graph[target]

		if !ok1 || !ok2 {
			res[i] = -1.0
			continue
		}

		div, canReach := dfs(start, target, visited)
		if !canReach {
			res[i] = -1.0
		} else {
			res[i] = div
		}
	}

	return res
}

