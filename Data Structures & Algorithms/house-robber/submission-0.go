func rob(nums []int) int {

	var helper func(i int, memo map[int]int) int 
	helper = func(i int, memo map[int]int) int {
		if i >= len(nums) {
			return 0 
		}

		if val, ok := memo[i]; ok {
			return val 
		}

		memo[i] = max(nums[i]+helper(i+2, memo), helper(i+1, memo))
		return memo[i]
	}

	return helper(0, map[int]int{})
}

