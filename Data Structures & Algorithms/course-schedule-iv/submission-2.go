func checkIfPrerequisite(numCourses int, prerequisites [][]int, queries [][]int) []bool {
	reachable := make([][]bool, numCourses)

	for i := range reachable {
		reachable[i] = make([]bool, numCourses)
	}

	for _, pr := range prerequisites {
		reachable[pr[0]][pr[1]] = true
	}

	for k := 0; k < numCourses; k++ {
		for i := 0; i < numCourses; i++ {
			for j := 0; j < numCourses; j++ {
				if reachable[i][k] && reachable[k][j] {
					reachable[i][j] = true
				}
			}
		}
	}

	res := make([]bool, 0, len(queries))

	for _, q := range queries {
		res = append(res, reachable[q[0]][q[1]])
	}

	return res
}


