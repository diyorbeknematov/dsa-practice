func countSubstrings(s string) int {
    if len(s) == 0 {
		return 0 
	}

	n := len(s)
	res := n 
	
	dp := make([][]bool, n)

	for i := range dp {
		dp[i] = make([]bool, n)

		dp[i][i] = true // dp[i][i] = single character 

		if i < n - 1 && s[i] == s[i+1] {
			dp[i][i+1] = true 
			res ++
		}
	}

	for l := 3; l <= n; l ++ {
		for i := 0; i <= n - l; i ++ {
			j := i + l - 1 

			if s[i] == s[j] && dp[i+1][j-1] {
				dp[i][j] = true 
			}

			if dp[i][j] {
				res++
			}
		}
	}

	return res
}

// abc 
// [f, f, f]
// [f, f, f]
// [f, f, f]

// dp[0][0] = a > palindrome
// dp[1][1] = b > palindrome 
// dp[2][2] = c >  palindrome 
// dp[0][1] = ab -> not pal 
// dp[1][2] = bc -> not pal 
// dp[0][2] = s[i] == s[j] && dp[i][j]

// [t, f, f]
// [f, t, f]
// [f, f, t]
// res = 3 