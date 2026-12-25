func stoneGameIII(stoneValue []int) string {
    n := len(stoneValue)
    dp := make([]int, n+1)

    for i := n - 1; i >= 0; i-- {
        sum := 0
        pick := stoneValue[i] - dp[i+1]

        for j := 1; j <= 3 && i+j <= n; j++ {
            sum += stoneValue[i+j-1]
            pick = max(pick, sum-dp[i+j])
        }

        dp[i] = pick
    }

    if dp[0] > 0 {
        return "Alice"
    }
    if dp[0] < 0 {
        return "Bob"
    }
    return "Tie"
}