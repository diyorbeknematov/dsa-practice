func stoneGameIII(stoneValue []int) string {
	cache := make(map[int]int)

	var helper func(i int) int 
	helper = func(i int) int {
		if i == len(stoneValue) {
			return 0
		}

		if val, ok := cache[i]; ok {
			return val 
		}

		pick := stoneValue[i] - helper(i+1)

		s := stoneValue[i]
		for j := 2; j <= 3; j ++ {
			if i + j > len(stoneValue) {
				continue
			}
			s += stoneValue[i+j-1]
			p := s - helper(i+j)
			pick = max(pick, p)
		}

		cache[i] = pick
		return pick
	}

	diff := helper(0)

	if diff > 0 {
		return "Alice"
	}

	if diff < 0 {
		return "Bob"
	}

	return "Tie"
}
