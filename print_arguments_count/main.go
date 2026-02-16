package main

import (
	"os"

	"github.com/alem-platform/ap"
)

// func printLn(s []string) {
// 	for i := range s {
// 		for _, a := range s[i] {
// 			ap.PutRune(a)
// 		}
// 		ap.PutRune('\n')
// 	}
// }

func main() {
	args := os.Args
	m := map[string]int{}
	for i := 1; i < len(args); i++ {
		if m[args[i]] != 0 {
			m[args[i]]++
		} else {
			m[args[i]] = 1
		}
	}
	PutNumber2(len(m))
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
	ap.PutRune('\n')
}
