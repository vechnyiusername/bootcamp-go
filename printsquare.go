package bootcamp

import "github.com/alem-platform/ap"

func PrintSquare(w int) {
	for x := 0; x < w; x++ {
		for y := 0; y < w; y++ {
			ap.PutRune('0')

			if y != w-1 {
				ap.PutRune(' ')
			}

		}
		ap.PutRune('\n')
	}
}
