
func rob(nums []int) int {
    r1, r2 := 0, 0 

	for _, num := range nums {
		r1, r2 = r2, max(r1+num, r2)
	}

	return r2
}

