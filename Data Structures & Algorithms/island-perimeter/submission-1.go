
func islandPerimeter(grid [][]int) int {
    visited := make(map[[2]int]bool)

    var dfs func(int, int) int

    dfs = func(i, j int) int {
        if i < 0 || j < 0 ||
            i >= len(grid) || j >= len(grid[0]) ||
            grid[i][j] == 0 {
            return 1
        }

        if visited[[2]int{i, j}] {
            return 0
        }

        visited[[2]int{i, j}] = true

        perim := dfs(i, j+1)
        perim += dfs(i+1, j)
        perim += dfs(i, j-1)
        perim += dfs(i-1, j)

        return perim
    }

    for i := 0; i < len(grid); i++ {
        for j := 0; j < len(grid[0]); j++ {
            if grid[i][j] == 1 {
                return dfs(i, j)
            }
        }
    }

    return 0
}

