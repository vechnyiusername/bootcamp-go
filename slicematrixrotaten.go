package bootcamp

func SliceMatrixRotateN(matrix [][]rune, turns int) {
	n := len(matrix)

	if n == 0 || n != len(matrix[0]) {
		return
	}

	turns = ((turns % 4) + 4) % 4

	for t := 0; t < turns; t++ {

		result := make([][]rune, n)
		for i := range result {
			result[i] = make([]rune, n)
		}

		for i := 0; i < n; i++ {
			for j := 0; j < n; j++ {
				result[j][n-1-i] = matrix[i][j]
			}
		}

		for i := 0; i < n; i++ {
			for j := 0; j < n; j++ {
				matrix[i][j] = result[i][j]
			}
		}
	}
}
