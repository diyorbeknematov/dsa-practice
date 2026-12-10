
func minCostConnectPoints(points [][]int) int {
    n := len(points)
    if n <= 1 {
        return 0
    }

    minDist := make([]int, n)
    visited := make([]bool, n)

    for i := 1; i < n; i++ {
        minDist[i] = manhattanDist(points[0], points[i])
    }

    visited[0] = true
    totalCost := 0

    for i := 0; i < n-1; i++ {
        u := -1
        minD := math.MaxInt

        for j := 0; j < n; j++ {
            if !visited[j] && minDist[j] < minD {
                minD = minDist[j]
                u = j
            }
        }

        visited[u] = true
        totalCost += minD

        for v := 0; v < n; v++ {
            if !visited[v] {
                d := manhattanDist(points[u], points[v])
                if d < minDist[v] {
                    minDist[v] = d
                }
            }
        }
    }

    return totalCost
}

func manhattanDist(a, b []int) int {
    return abs(a[0]-b[0]) + abs(a[1]-b[1])
}

func abs(x int) int {
    if x < 0 {
        return -x
    }
    return x
}

