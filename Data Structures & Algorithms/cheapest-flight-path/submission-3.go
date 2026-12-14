func findCheapestPrice(n int, flights [][]int, src int, dst int, k int) int {

	dist := make([]int, n)
	for i := range dist {
		dist[i] = math.MaxInt
	}
	dist[src] = 0

	for i := 0; i < k+1; i++ {
		nextDist := slices.Clone(dist)

		for _, flight := range flights {
			from := flight[0]
			to := flight[1]
			price := flight[2]
			
			if dist[from] == math.MaxInt {
				continue
			}

			nextDist[to] = min(nextDist[to], dist[from]+price)
		}

		dist = nextDist
	}

	if dist[dst] == math.MaxInt {
		return -1
	}

	return dist[dst]
}
