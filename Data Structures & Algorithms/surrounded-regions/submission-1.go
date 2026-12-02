func solve(board [][]byte) {
	if len(board) == 0 {
		return 
	}

	m, n := len(board), len(board[0])
	
	var dfs func(r, c int) 
	dfs = func(r, c int) {
		if r < 0 || r >= m || c < 0 || c >= n {
			return
		}

		if board[r][c] != 'O' {
			return 
		}

		board[r][c] = '#'
		dfs(r, c+1)
		dfs(r, c-1)
		dfs(r+1, c)
		dfs(r-1, c)
	}

	for j := 0; j < n; j ++ {
		if board[0][j] == 'O' {
			dfs(0, j)
		}

		if board[m-1][j] == 'O' {
			dfs(m-1, j)
		}
	}

	for i := 0; i < m; i ++ {
		if board[i][0] == 'O' {
			dfs(i, 0)
		}

		if board[i][n-1] == 'O' {
			dfs(i, n-1)
		}
	}

	for i := 0; i < m; i ++ {
		for j := 0; j < n; j ++ {
			if board[i][j] == '#' {
				board[i][j] = 'O'
			} else if board[i][j] == 'O' {
				board[i][j] = 'X'
			}
		}
	}
}
