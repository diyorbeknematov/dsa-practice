func combinationSum4(nums []int, target int) int {
    dp := make([]int, target+1)
	dp[0] = 1

	for s := 1; s <= target; s++ {
        for _, num := range nums {
            if s >= num {
                dp[s] += dp[s-num]
            }
        }
    }

    return dp[target]
}