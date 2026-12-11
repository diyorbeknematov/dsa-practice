func foreignDictionary(words []string) string {

    graph := make(map[byte][]byte)
	indegree := make(map[byte]int)

	for _, word := range words {
		for i := 0; i < len(word); i++ {
			ch := word[i]
			if _, exists := graph[ch]; !exists {
				graph[ch] = []byte{}
				indegree[ch] = 0
			}
		}
	}

	edgeSet := make(map[byte]map[byte]bool)
	for i := 1; i < len(words); i ++ {
		w1, w2 := words[i-1], words[i]
		index := 0 

		for index < len(w1) && index < len(w2) {
			if w1[index] != w2[index] {
				break 
			}
			index++
		}

		if index == len(w2) && len(w1) > len(w2) {
			return ""
		}

		if index < len(w1) && index < len(w2) {
			a, b := w1[index], w2[index]

			if edgeSet[a] == nil {
				edgeSet[a] = make(map[byte]bool)
			}

			if !edgeSet[a][b] {
				graph[a] = append(graph[a], b)
				indegree[b]++
				edgeSet[a][b] = true
			}
		}
	}

	q := []byte{}
	for n, d := range indegree {
		if d == 0 {
			q = append(q, n)
		}
	}

	res := make([]byte, 0, 26)
	for len(q) > 0 {
		curr := q[0]
		q = q[1:]
		res = append(res, curr)

		for _, nei := range graph[curr] {
			indegree[nei]--

			if indegree[nei] == 0 {
				q = append(q, nei)
			}
		}	
	}

	if len(res) != len(graph) {
		return ""
	}

	return string(res)
}
