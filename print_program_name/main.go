package main

import (
	"os"

	"github.com/alem-platform/ap"
)

func printLn(s string) {
	for _, a := range s {
		ap.PutRune(a)
	}
	ap.PutRune('\n')
}

func main() {
	args := os.Args
	slice := string(args[0][2:])
	printLn(slice)
}
