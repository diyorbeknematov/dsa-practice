func lengthOfLIS(nums []int) int {
	dp := make([]int, len(nums))
	for i := 0; i < len(nums); i++ {
		dp[i] = 1001
	}
	
	for i := 0; i < len(nums); i++ {
		val := nums[i]
		l := -1
		r := len(nums) - 1
		for r-l > 1 {
			med := (l + r) / 2
			if dp[med] >= val {
				r = med
			} else {
				l = med
			}
		}
		dp[r] = val
	}
	res := 0
	for i := 0; i < len(nums); i++ {
		if dp[i] < 1001 {
			res++
		}
	}
	return res
}