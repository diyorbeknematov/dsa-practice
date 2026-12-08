func ladderLength(beginWord string, endWord string, wordList []string) int {
    wordSet := make(map[string]bool)

	for _, w := range wordList {
		wordSet[w] = true
	}

	if !wordSet[endWord] {
		return 0
	}

	queue := []string{beginWord}
	delete(wordSet, beginWord)

	numOfTransform := 0 

	for len(queue) > 0 {
		size := len(queue)
		numOfTransform ++
		
		for i := 0; i < size; i ++ {
			word := queue[0]
			queue = queue[1:]

			chars := []byte(word)
			for j := 0; j < len(chars); j++ {
				original := chars[j]

				for k := 0; k < 26; k++ {
					chars[j] = byte('a' + k)

					w := string(chars)

					if wordSet[w] {
						if w == endWord {
							return numOfTransform + 1
						}

						queue = append(queue, w)
						delete(wordSet, w)
					}
				}

				chars[j] = original
			}
		}
	}

	return 0
} 

