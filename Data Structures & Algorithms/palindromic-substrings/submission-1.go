func countSubstrings(s string) int {
    if len(s) == 0 {
		return 0 
	}

	n := len(s)
	res := 0 
	
	for i := 0; i < n; i ++ {
		left, right := i, i 

		for left >= 0 && right < n && s[left] == s[right] {
			res++

			left--
			right++
		}

		left, right = i, i+1
		for left >= 0 && right < n && s[left] == s[right] {
			res++

			left--
			right++
		}
	}

	return res
}
