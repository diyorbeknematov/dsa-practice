
func longestPalindrome(s string) string {
    resLen := 0
    res := 0

    for i := 0; i < len(s); i++ {
        // Odd length
        left, right := i, i

        for left >= 0 && right < len(s) && s[left] == s[right] {
            left--
            right++
        }

        length := right - left - 1
        if resLen < length {
            resLen = length
            res = left + 1
        }

        // Even length
        left, right = i, i+1

        for left >= 0 && right < len(s) && s[left] == s[right] {
            left--
            right++
        }

        length = right - left - 1
        if resLen < length {
            resLen = length
            res = left + 1
        }
    }

    return s[res : res+resLen]
}
