func numIslands(grid [][]byte) int {
	if len(grid) == 0 {
		return 0
	}
	cnt, rows, cols := 0, len(grid), len(grid[0]) 
	var dfs func(i, j int) 
	dfs = func(i, j int) {
		if i < 0 || rows <= i || j < 0 || cols <= j || grid[i][j] != '1' {
			return
		}

		grid[i][j] = '0'
		dfs(i+1, j)
		dfs(i-1, j)
		dfs(i, j+1)
		dfs(i, j-1)
		return
	} 

	for i := 0; i < rows; i++ {
		for j := 0; j < cols; j++ {
			if grid[i][j] == '1' {
				cnt++
				dfs(i, j)
			}
		}
	}
	return cnt
}
