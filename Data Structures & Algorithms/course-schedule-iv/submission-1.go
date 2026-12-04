func checkIfPrerequisite(numCourses int, prerequisites [][]int, queries [][]int) []bool {
	graph := make(map[int][]int)

	for _, pr := range prerequisites {
		graph[pr[0]] = append(graph[pr[0]], pr[1])
	}

	var dfs func(crs, target int, memo map[int]bool) bool 
	dfs = func(crs, target int, memo map[int]bool) bool {
		if canReach, ok := memo[crs]; ok {
			return canReach
		}

		if crs == target {
			return true
		}

		for _, nei := range graph[crs] {
			if dfs(nei, target, memo) {
				memo[crs] = true
				return true
			}
		}
		memo[crs] = false
		return false
	}

	res := []bool{}
	for _, query := range queries {
		pre, crs := query[0], query[1]
		memo := make(map[int]bool)

		ans := dfs(pre, crs, memo)
    	res = append(res, ans)
	}
	
	return res
}


