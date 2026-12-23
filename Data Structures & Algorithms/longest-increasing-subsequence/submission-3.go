func lengthOfLIS(nums []int) int {
    n := len(nums)

    dp := make([][]int, n)
    for i := range dp {
        dp[i] = make([]int, n+1)
        for j := range dp[i] {
            dp[i][j] = -1
        }
    }

    var dfs func(i, j int) int

    dfs = func(i, j int) int {
        if i >= n {
            return 0
        }

        if dp[i][j+1] != -1 {
            return dp[i][j+1]
        }

        take := 0
        if j == -1 || nums[i] > nums[j] {
            take = 1 + dfs(i+1, i)
        }

        skip := dfs(i+1, j)

        dp[i][j+1] = max(take, skip)

        return dp[i][j+1]
    }

    return dfs(0, -1)
}