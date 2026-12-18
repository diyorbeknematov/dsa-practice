
func longestPalindrome(s string) string {
	if len(s) == 0 {
		return ""
	}

    n := len(s)
	maxLen := 1
	start := 0

	dp := make([][]bool, n)
	for i := range dp {
		dp[i] = make([]bool, n)

		dp[i][i] = true

		if i < n-1 && s[i] == s[i+1] {
			dp[i][i+1] = true
			maxLen = 2
        	start = i
		}
	}

	for l := 3; l <= n; l++ {
		for i := 0; i <= n-l; i++ {
			j := i + l - 1

			if s[i] == s[j] && dp[i+1][j-1] {
				dp[i][j] = true
			}

			length := j - i + 1
			if dp[i][j] && length > maxLen {
				maxLen = length
				start = i
			}
		}
	}

	return s[start : start + maxLen]
}
