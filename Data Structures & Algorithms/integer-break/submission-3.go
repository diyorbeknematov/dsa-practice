func integerBreak(n int) int {
	dp := make([]int, n+1)
	dp[2] = 1 

	for i := 2; i <= n; i ++ {
		for j := 1; j <= i / 2; j ++ {
			c := max(j * (i - j), j * dp[i-j])
			dp[i] = max(dp[i], c)
		}
	} 

	return dp[n]
}


