package main

import (
	"bufio"
	"os"

	"github.com/alem-platform/ap"
)

func print2(s string) {
	for _, a := range s {
		ap.PutRune(a)
	}
}

func main() {
	var args []string = os.Args
	var filename string

	if len(args) > 1 {
		for i := 1; i < len(args); i++ {
			filename = args[i]

			file, err := os.Open(filename)
			if err != nil {
				print2("my_cat: ")
				print2(filename)
				print2(": No such file or directory")
			}

			scanner := bufio.NewScanner(file)
			for scanner.Scan() {
				print2(scanner.Text())
			}
			ap.PutRune('\n')
		}
	} else {
		print2("usage: my_cat file ...")
		ap.PutRune('\n')
	}
}
