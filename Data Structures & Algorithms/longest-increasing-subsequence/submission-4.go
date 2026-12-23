func lengthOfLIS(nums []int) int {
    memo := make(map[int]int)

	var dfs func(i int) int 
	dfs = func(i int) int {
		if i >= len(nums) {
			return 0 
		}

		if val, ok := memo[i]; ok {
			return val 
		}

		res := 1
		for j := i + 1; j < len(nums); j++ {
			if nums[j] > nums[i] {
				res = max(res, dfs(j)+1)
			}
		}

		memo[i] = res 
		return res 
	}

	ans := 0 
	for i := 0; i < len(nums); i ++ {
		ans = max(ans, dfs(i))
	}

	return ans
}


