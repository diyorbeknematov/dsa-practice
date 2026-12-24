func numSquares(n int) int {
	dp := make([]int, n+1)
	dp[0] = 0 

	for s := 1; s <= n; s ++ {
		dp[s] = s
		for i := 1; i * i <= s; i ++ {
			candidate := 1 + dp[s-i*i]
			dp[s] = min(dp[s], candidate)
		}
	}

	return dp[n]
}
