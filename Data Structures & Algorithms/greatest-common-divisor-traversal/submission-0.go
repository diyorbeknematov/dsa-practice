func canTraverseAllPairs(nums []int) bool {
	graph := make(map[int][]int)

	for i := 0; i < len(nums); i ++ {
		for j := i+1; j < len(nums); j ++ {
			if i != j && gcd(nums[i], nums[j]) > 1 {
				graph[i] = append(graph[i], j)
				graph[j] = append(graph[j], i)
			}
		}
	}

	count := 0 
	visited := make([]bool, len(nums))
	var dfs func(node int)
	dfs = func(node int) {
		if visited[node] {
			return 
		}

		visited[node] = true
		count++

		for _, nei := range graph[node] {
			dfs(nei)
		}
	}

	dfs(0)
	return count == len(nums)
}

func gcd(a, b int) int {
	for b != 0 {
		a, b = b, a % b 
	}

	return a
}
