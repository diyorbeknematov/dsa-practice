func maxProduct(nums []int) int {
	if len(nums) == 0 {
		return 0 
	}

    res := nums[0]

	oldMax, oldMin :=  nums[0], nums[0]
	for i := 1; i < len(nums); i ++ {
		currMax := nums[i]
		currMax = max(currMax, oldMax * nums[i])
		currMax = max(currMax, oldMin * nums[i])

		currMin := nums[i]
		currMin = min(currMin, oldMin * nums[i])
		currMin = min(currMin, oldMax * nums[i])

		res = max(res, currMax)

		oldMax = currMax 
		oldMin = currMin 
	}
	
	return res
}

