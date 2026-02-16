package bootcamp

func ValidSudoku(n [9][9]int) bool {
	m := make(map[int][][]int)
	for i := 0; i < 9; i++ {
		for j := 0; j < 9; j++ {
			num := n[i][j]
			if num == 0 {
				continue
			}
			locs := m[num]
			for k := range locs {
				// Check row, column, and 3x3 box conditions
				if locs[k][0] == i || locs[k][1] == j || (locs[k][0]/3 == i/3 && locs[k][1]/3 == j/3) {
					return false
				}
			}
			m[num] = append(m[num], []int{i, j})
		}
	}

	return true
}
