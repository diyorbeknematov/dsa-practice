func canPartition(nums []int) bool {
    if len(nums) <= 1 {
        return false
    }

    sumOfArr := 0
    for _, num := range nums {
        sumOfArr += num
    }

    if sumOfArr%2 != 0 {
        return false
    }

    target := sumOfArr / 2

	memo := make([][]int8, len(nums)+1)

	for i := range memo {
		memo[i] = make([]int8, target+1)

		for j := range memo[i] {
			memo[i][j] = -1
		}
	}

    var helper func(start int, sumOfSub int) bool
    helper = func(start int, sumOfSub int) bool {
        if sumOfSub == target {
			return true
		}

		if sumOfSub > target || start >= len(nums) {
			return false
		}

		if memo[start][sumOfSub] != -1 {
			return memo[start][sumOfSub] == 1
		}

        for i := start; i < len(nums); i++ {
            if helper(i+1, sumOfSub+nums[i]) {
				memo[start][sumOfSub] = 1
                return true
            }
        }

		memo[start][sumOfSub] = 0
        return false
    }

    return helper(0, 0)
}