func numSquares(n int) int {
    cache := make(map[int]int)

    var helper func(target int) int

    helper = func(target int) int {
        if target == 0 {
            return 0
        }

        if val, ok := cache[target]; ok {
            return val
        }

        numOfSquare := target

        for i := 1; i*i <= target; i++ {
            candidate := 1 + helper(target-i*i)

            numOfSquare = min(numOfSquare, candidate)
        }

        cache[target] = numOfSquare
        return numOfSquare
    }

    return helper(n)
}