package bootcamp

import "github.com/alem-platform/ap"

func PutNumber(n int) {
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

// func main() {
// 	PutNumber(2024)
// 	// Output:
// 	// 2024
// }
