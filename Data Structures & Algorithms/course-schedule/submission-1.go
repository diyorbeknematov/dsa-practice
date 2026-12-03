func canFinish(numCourses int, prerequisites [][]int) bool {
	if len(prerequisites) == 0 {
		return true
	}

    state := make([]int, numCourses)
	graph := make(map[int][]int)

	for _, pr := range prerequisites {
		graph[pr[1]] = append(graph[pr[1]], pr[0])
	}

	var dfs func(node int) bool 
	dfs = func(node int) bool {
		if state[node] == 1 {
			return false
		}

		if state[node] == 2 {
			return true
		}
		
		state[node] = 1
		for _, n := range graph[node] {
			if !dfs(n) {
				return false
			}

		}
		state[node] = 2
		return true
	}

	for i := 0; i < numCourses; i ++ {
		if !dfs(i) {
			return false
		}
	}

	return true
}

// [[1,0], [2,1], [3,2], [0,2]]
// {0:[1], 1:[2], 2:[3, 0]}
// state=[2,2,2,2] true
// 

