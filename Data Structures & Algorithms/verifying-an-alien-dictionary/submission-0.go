func isAlienSorted(words []string, order string) bool {
	var rank [26]int

	for i := 0; i < len(order); i++ {
		rank[order[i]-'a'] = i
	}

	for i := 1; i < len(words); i ++ {
		j := 0 

		for j < len(words[i-1]) && j < len(words[i]) {
			if rank[words[i-1][j]-'a'] > rank[words[i][j]-'a'] {
				return false 
			}

			if rank[words[i-1][j]-'a'] < rank[words[i][j]-'a'] {
				break 
			}

			j++
		}

		if j == len(words[i]) && len(words[i-1]) > len(words[i]) {
			return false
		}
	}

	return true
}
