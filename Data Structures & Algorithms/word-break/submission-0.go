func wordBreak(s string, wordDict []string) bool {
    wordSet := make(map[string]bool)

	for _, w := range wordDict {
		wordSet[w] = true
	}

	memo := make(map[int]bool)

	var helper func(i int) bool 
	helper = func(i int) bool {
		if i >= len(s) {
			return true
		}

		if val, ok := memo[i]; ok {
			return val
		}
		
		for j := i+1; j <= len(s); j ++ {
			sub := s[i:j]

			if wordSet[sub] && helper(j) {
				memo[i] = true
				return true
			}
		}

		memo[i] = false
		return false
	}

	return helper(0)
}
