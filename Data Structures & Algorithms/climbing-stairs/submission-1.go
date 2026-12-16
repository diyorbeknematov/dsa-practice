func climbStairs(n int) int {
    if n <= 2 {
        return n
    }

    dp := make([]int, n+1)
    dp[1] = 1
    dp[2] = 2

    for i := 3; i <= n; i++ {
        dp[i] = dp[i-1] + dp[i-2]
    }

    return dp[n]
}

// n=1 -> 1 
// n=2 -> 2  1-1, 2
// n=3 -> 3  1-1-1, 1-2, 2-1
// n=4 -> n3+n2= 2+3 = 5
