package main

import "github.com/alem-platform/ap"

func main() {
	for i := 97; i < 123; i++ {
		ap.PutRune(rune(i))
		b := i - 32
		ap.PutRune(rune(b))
	}
	ap.PutRune('\n')
}
