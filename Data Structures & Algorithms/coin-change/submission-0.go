
func coinChange(coins []int, amount int) int {
    memo := make(map[int]int)

    var dp func(target int) int
    dp = func(target int) int {
        if target == 0 {
            return 0
        }

        if target < 0 {
            return math.MaxInt
        }

        if val, ok := memo[target]; ok {
            return val
        }

        minCoins := math.MaxInt

        for _, c := range coins {
            res := dp(target - c)

            if res != math.MaxInt && res+1 < minCoins {
                minCoins = res + 1
            }
        }

        memo[target] = minCoins
        return minCoins
    }

    res := dp(amount)

    if res == math.MaxInt {
        return -1
    }

    return res
}
