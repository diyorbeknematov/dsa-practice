func integerBreak(n int) int {
	cache := make(map[int]int)

	var helper func(target int) int 
	helper = func(target int) int {
		if target == n {
			return 1
		}
		
		if target > n {
			return 0
		}

		if val, ok := cache[target]; ok {
			return val 
		}

		k := 1
		for i := 1; i <= (n+1)/2 && target+i <= n; i++ {
			c := i * helper(target+i)
			k = max(k, c)
		}

		cache[target] = k
		return k 
	}

	return helper(0)
}

// t=0  f, f, k=4 1*helper(1)
// t=1  f, f, k=4 1 * helper(1+1)
// t=2  f, f, k=4, 1 * helper(3)
// t=3  f, f, k=4, 1 * helper(4) return 1 
// cache[3] = 1 
// cache[2] = 1 
// cache[1] = 1 
// t=0  2 * helper(0 + 2)
// t=2  f, 1 

