func solve(board [][]byte) {
	if len(board) == 0 {
		return 
	}

	m, n := len(board), len(board[0])
	var cells [][]int
    visited := make([][]bool, m)
	for i := range visited {
		visited[i] = make([]bool, n)
	}

	var dfs func(r, c int) bool
	dfs = func(r, c int) bool {
		if r < 0 || r >= m || c < 0 || c >= n {
			return false
		}

		if board[r][c] == 'X' || visited[r][c] {
			return true
		}

		visited[r][c] = true
		cells = append(cells, []int{r,c})
		touchesEdge := r == 0 || r == m-1 || c == 0 || c == n-1

		left := dfs(r, c-1)
		right := dfs(r, c+1)
		up := dfs(r-1, c)
		down := dfs(r+1, c)

		return !touchesEdge && left && right && up && down
	}

	for i := 0; i < m; i ++ {
		for j := 0; j < n; j ++ {
			if board[i][j] == 'X' || visited[i][j] {
				continue
			}
			
			cells = nil
			isSurrounded := dfs(i, j)

			if isSurrounded {
				for _, c := range cells {
					board[c[0]][c[1]] = 'X'
				}
			}
		}
	}

}
