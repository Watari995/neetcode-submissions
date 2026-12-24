func maxAreaOfIsland(grid [][]int) int {
   if len(grid) == 0 {
	return 0
   }
   maxArea, rows, cols := 0, len(grid), len(grid[0])
   var dfs func(i, j int) int
   dfs = func(i, j int) int {
	if i < 0 || i >= rows || j < 0 || j >= cols || grid[i][j] != 1 {
		return 0
	}

	grid[i][j] = 0
	// add own island (1)
	return 1 + dfs(i+1, j) + dfs(i-1, j) + dfs(i, j+1) + dfs(i, j-1)
   } 

   for i := 0; i < rows; i++ {
	for j := 0; j < cols; j++ {
		if grid[i][j] == 1 {
			maxArea = max(maxArea, dfs(i, j))
		}
	}
   }
   return maxArea
}
