package main

import (
	"os"

	"github.com/alem-platform/ap"
)

func printLn(s []string) {
	for i := range s {
		for _, a := range s[i] {
			ap.PutRune(a)
		}
		ap.PutRune('\n')
	}
}

func main() {
	args := os.Args
	count := 1
	m := map[string]int{}
	for i := range args {
		if m[args[i]] != 0 {
			count++
		}
		m[args[i]] = count
	}

	printLn(args[1:])
}
