func findJudge(n int, trust [][]int) int {
	outDegree := make([]int, n+1) // the person trusts to how many people 
	inDegree := make([]int, n+1) // how many peopel trust to the person

	for _, t := range trust {
		outDegree[t[0]]++
		inDegree[t[1]]++
	}

	for i := 1; i <= n; i ++ {
		if inDegree[i] - outDegree[i] == n - 1 {
			return i
		}
	}

	return -1
}
