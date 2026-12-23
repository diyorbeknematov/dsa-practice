func canPartition(nums []int) bool {
    sumOfArr := 0
    for _, num := range nums {
        sumOfArr += num
    }

    if sumOfArr%2 != 0 {
        return false
    }

    target := sumOfArr / 2
	dp := make([]bool, target+1)
	dp[0] = true

	for _, num := range nums {
		for s := target; s >= num; s-- {
			if dp[s-num] {
				dp[s] = true
			}
		}
	}

	return dp[target]
}