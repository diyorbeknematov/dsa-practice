func canFinish(numCourses int, prerequisites [][]int) bool {
	graph := make(map[int][]int)
	indegree := make([]int, numCourses)

	for _, pr := range prerequisites {
		graph[pr[1]] = append(graph[pr[1]], pr[0])
		indegree[pr[0]]++
	}

	queue := make([]int, 0)
	for c, dep := range indegree {
		if dep == 0 {
			queue = append(queue, c)
		}
	}

	processed := 0

	for len(queue) > 0 {
		c := queue[0]
		queue = queue[1:]
		processed++

		for _, adj := range graph[c] {
			indegree[adj]--

			if indegree[adj] == 0 {
				queue = append(queue, adj)
			}
		}
	}

	return processed == numCourses
}


