package main

import "github.com/alem-platform/ap"

func PrintClock() {
	for h1 := 48; h1 < 51; h1++ {
		for h2 := 48; h2 < 58; h2++ {
			if h1 != 50 || h2 != 52 {
				for m1 := 48; m1 < 54; m1++ {
					for m2 := 48; m2 < 58; m2++ {
						if m1 != 54 || m2 != 48 {
							ap.PutRune(rune(h1))
							ap.PutRune(rune(h2))
							ap.PutRune(rune(':'))
							ap.PutRune(rune(m1))
							ap.PutRune(rune(m2))
							ap.PutRune('\n')
						} else {
							break
						}
					}
				}
			} else {
				break
			}
		}
	}
}

func main() {
	PrintClock()
}
