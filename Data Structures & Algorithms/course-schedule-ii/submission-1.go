func findOrder(numCourses int, prerequisites [][]int) []int {
    graph := make(map[int][]int)
	indegree := make([]int, numCourses)
	
	for _, pr := range prerequisites {
		graph[pr[1]] = append(graph[pr[1]], pr[0])
		indegree[pr[0]]++
	}

	q := make([]int, 0, numCourses)
	for crs, deg := range indegree {
		if deg == 0 {
			q = append(q, crs)
		}
	}

	res := make([]int, 0, numCourses)
	finish := 0 
	for len(q) > 0 {
		crs := q[0]
		q = q[1:]
		finish++
		res = append(res, crs)

		for _, nei := range graph[crs] {
			indegree[nei]--

			if indegree[nei] == 0 {
				q = append(q, nei)
			}
		}
	}

	if finish != numCourses {
		return []int{}
	}
	
	return res
}

