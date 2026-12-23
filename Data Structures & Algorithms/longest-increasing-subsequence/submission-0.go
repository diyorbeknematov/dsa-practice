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
				res = max(res, 1+dfs(j))
			}
		}

		memo[i] = res
		return res

	}

	result := 0

    for i := 0; i < len(nums); i++ {
        result = max(result, dfs(i))
    }

    return result

}


