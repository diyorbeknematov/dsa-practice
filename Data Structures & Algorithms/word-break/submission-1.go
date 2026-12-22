func wordBreak(s string, wordDict []string) bool {
    wordSet := make(map[string]bool)

	for _, w := range wordDict {
		wordSet[w] = true
	}

	dp := make([]bool, len(s)+1)
	dp[len(s)] = true

	for i := len(s)-1; i >= 0; i-- {
        for j := i+1; j <= len(s); j++ {
            sub := s[i:j]

            if wordSet[sub] && dp[j] {
                dp[i] = true
                break
            }
        }
    }

    return dp[0]
}
