func rob(nums []int) int {
	n := len(nums)
	if n == 1 {
		return nums[0]
	}

	var helper func(i, n int, memo map[int]int) int 
	helper = func(i, n int, memo map[int]int) int {
		if i >= n {
			return 0 
		}

		if val, ok := memo[i]; ok {
			return val 
		}

		memo[i] = max(nums[i]+helper(i+2, n, memo), helper(i+1, n, memo))
		return memo[i]
	}

	return max(
		helper(0, n-1, map[int]int{}),
		helper(1, n, map[int]int{}),
	)
}

