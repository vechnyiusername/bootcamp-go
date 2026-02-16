package bootcamp

import "github.com/alem-platform/ap"

func ArrayPrint(arr [20]int) {
	for i := 0; i < len(arr); i++ {
		if i != 0 {
			ap.PutRune(' ')
		}
		PutNumber2(arr[i])
		if arr[i] == 0 {
			ap.PutRune(' ')
			ap.PutRune('0')
			ap.PutRune('0')
			ap.PutRune(' ')
		}
	}
}

func PutNumber2(n int) {
	if n < 0 {
		ap.PutRune('-')
		n = -n
	}
	digits := []int{}
	for n > 0 {
		digit := n % 10
		digits = append(digits, digit)
		n /= 10
	}

	for i := len(digits) - 1; i >= 0; i-- {
		ap.PutRune(rune(digits[i] + 48))
	}
}
