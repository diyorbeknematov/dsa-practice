func numDecodings(s string) int {
    memo := make(map[int]int)

	var dp func(index int, memo map[int]int) int 
	dp = func(index int, memo map[int]int) int {
		if index >= len(s) {
			return 1 
		}

		if s[index] == '0' {
			return 0 
		}

		if val, ok := memo[index]; ok {
			return val 
		}

		ways := dp(index+1, memo)

		if index+1 < len(s) {
			num, _ := strconv.Atoi(s[index : index+2])

			if num >= 10 && num <= 26 {
				ways += dp(index+2, memo)
			}
		}

		memo[index] = ways 
		return ways
	}

	return dp(0, memo)
}
