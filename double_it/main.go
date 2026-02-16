package main

import (
	"fmt"

	"github.com/alem-platform/ap"
)

func PutNumber(n int) {
	if n < 0 {
		ap.PutRune('-')
		n = -n
	}
	if n == 0 {
		ap.PutRune('0')
		return
	}
	d := []rune{}
	for n > 0 {
		x := n % 10
		d = append(d, rune('0'+x))
		n /= 10
	}
	for i := len(d) - 1; i >= 0; i-- {
		ap.PutRune(d[i])
	}
}

func main() {
	var L int
	fmt.Scanf("%d", &L)

	for i := 0; i < L; i++ {
		var num int
		fmt.Scanf("%d", &num)
		PutNumber(num * 2)
		if i < L-1 {
			ap.PutRune(' ')
		}
	}
}
