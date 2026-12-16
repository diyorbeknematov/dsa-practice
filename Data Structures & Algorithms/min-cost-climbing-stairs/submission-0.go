func minCostClimbingStairs(cost []int) int {
	if len(cost) < 2 {
		return 0
	}

	n := len(cost)
    dp := make([]int, n)

	dp[0] = cost[0] 
	dp[1] = cost[1]

	for i := 2; i < n; i ++ {
		dp[i] = min(dp[i-1], dp[i-2])+cost[i]
	}

	return min(dp[n-1], dp[n-2])
}
// cost[1,2,3,1]  step=1 or 2
// dp[0]=1
// dp[1]=2
