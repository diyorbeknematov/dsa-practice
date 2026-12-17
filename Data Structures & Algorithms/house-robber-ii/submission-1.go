func rob(nums []int) int {
	n := len(nums)
	if n == 1 {
		return nums[0]
	}

	var helper func(start, end int) int 
	helper = func(start, end int) int {
		dp := make([]int, end-start+2)

		for i := end - 1; i >= start; i -- {
			take := nums[i]+dp[i-start+2]
			skip := dp[i-start+1]

			dp[i-start] = max(take, skip)
		}

		return dp[0]
	}

	return max(
		helper(0, n-1), 
		helper(1, n),
	)
}

