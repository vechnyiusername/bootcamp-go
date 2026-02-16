package bootcamp

func SliceMatrixRotateClockwise(matrix [][]rune) {
	n := len(matrix)
	// Check if the matrix is square
	if n == 0 || n != len(matrix[0]) {
		return
	}

	// Create a new matrix to hold the rotated result
	result := make([][]rune, n)
	for i := range result {
		result[i] = make([]rune, n)
	}

	// Rotate the matrix clockwise
	for i := 0; i < n; i++ {
		for j := 0; j < n; j++ {
			result[j][n-1-i] = matrix[i][j]
		}
	}

	// Copy the result back to the original matrix
	for i := 0; i < n; i++ {
		for j := 0; j < n; j++ {
			matrix[i][j] = result[i][j]
		}
	}
}
