func findOrder(numCourses int, prerequisites [][]int) []int {
    graph := make(map[int][]int)
	
	for _, pr := range prerequisites {
		graph[pr[1]] = append(graph[pr[1]], pr[0])
	}

	state := make([]int, numCourses)
	res := make([]int, 0, numCourses)

	var dfs func(crs int) bool
	dfs = func(crs int) bool {
		if state[crs] == 1 {
			return false 
		}

		if state[crs] == 2 {
			return true
		}

		state[crs] = 1

		for _, nei := range graph[crs] {
			if !dfs(nei) {
				return false
			}
		}

		res = append([]int{crs}, res...)
		state[crs] = 2
		return true
	}

	for i := 0; i < numCourses; i ++ {
		if !dfs(i) {
			return []int{}
		}
	}

	return res
}

// {0:[1]}
// visit = {1:true}
