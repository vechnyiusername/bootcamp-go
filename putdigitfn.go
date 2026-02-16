package bootcamp

import "github.com/alem-platform/ap"

func PutDigit(n int) {
	if 0 <= n && n <= 9 {
		ap.PutRune(rune(n + '0'))
	}
}
