func combinationSum4(nums []int, target int) int {
    dp := make([]int, target+1)
    for i := range dp {
        dp[i] = -1
    }

    var backtrack func(s int) int
    backtrack = func(s int) int {
        if s == 0 {
            return 1
        }

        if s < 0 {
            return 0
        }

        if dp[s] != -1 {
            return dp[s]
        }

        res := 0

        for _, num := range nums {
            res += backtrack(s - num)
        }

        dp[s] = res
        return res
    }

    return backtrack(target)
}