package bootcamp

import (
	"github.com/alem-platform/ap"
)

func SliceMatrixPrint(matrix [][]rune) {
	i := 0

	for _, row := range matrix {

		for j, char := range row {
			if j > 0 {
				ap.PutRune(' ')
			}
			ap.PutRune(rune(char))
		}
		if i == len(matrix)-1 {
			break
		} else {
			ap.PutRune('\n')
		}
		i++
	}
}
