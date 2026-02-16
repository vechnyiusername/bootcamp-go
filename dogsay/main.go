package main

import (
	"os"

	"github.com/alem-platform/ap"
)

func main() {
	if len(os.Args) != 2 && len(os.Args) != 4 {
		PrintLn("usage: dogsay [-b cur|maltipoo|simple|tazy] text")
		return
	}
	dogTypes := map[string]string{
		"simple":   "  \\\n^..^      /\n/_/\\_____/\n   /\\   /\\\n  /  \\ /  \\",
		"maltipoo": "  \\\n   \\ __    __\n   o-''))_____\\\\\n   \"--__/ * * * )\n   c_c__/-c____/",
		"tazy":     "  \\                __\n   \\___________   /  \\\n               \\ / ..|\\\n                (_\\  |_)\n                /  \\@'\n               /     \\\n           _  /  `   |\n          \\\\ /  \\  | _\\\n           \\   /_ || \\\\_\n            \\____)|_) \\_)",
		"cur":      "   \\\n    \\ D\\___/\\\n     \\ (0_o)\n        (V)\n----oOo--U--oOo------\n_______|_______|_____",
	}
	selection := "simple"

	for i, arg := range os.Args[1:] {
		if arg == "-b" {
			if len(os.Args) != 4 {
				PrintLn("usage: dogsay [-b cur|maltipoo|simple|tazy] text")
				return
			}
			selection = os.Args[i+2]
		}
	}
	if dogTypes[selection] == "" {
		PrintLn("usage: dogsay [-b cur|maltipoo|simple|tazy] text")
		return
	}
	PrintDream(os.Args[len(os.Args)-1], true)
	PrintLn(dogTypes[selection])
}

func PrintDream(s string, isSimple bool) {
	width := 0
	lines := Split(s, "\n")
	height := len(lines)
	_ = height
	for _, l := range lines {
		if width < len(l) {
			width = len(l)
		}
	}
	if width == 0 {
		width = len(s)
	}
	ap.PutRune(' ')
	border := width + 2
	if isSimple {
		border = 6
	}
	for j := 0; j < border; j++ {
		ap.PutRune('_')
	}
	ap.PutRune('\n')

	for i, l := range lines {
		if height == 1 {
			ap.PutRune('<')
		} else {
			if i == 0 {
				ap.PutRune('/')
			} else if i == height-1 {
				ap.PutRune('\\')
			} else {
				ap.PutRune('|')
			}
		}
		ap.PutRune(' ')
		Print(l)
		for i := 0; i <= width-len(l); i++ {
			ap.PutRune(' ')
		}
		if height == 1 {
			ap.PutRune('>')
		} else {
			if i == 0 {
				ap.PutRune('\\')
			} else if i == height-1 {
				ap.PutRune('/')
			} else {
				ap.PutRune('|')
			}
		}
		ap.PutRune('\n')
	}

	ap.PutRune(' ')
	for j := 0; j < border; j++ {
		ap.PutRune('-')
	}
	ap.PutRune('\n')
}

func Print(s string) {
	for _, c := range s {
		ap.PutRune(c)
	}
}

func PrintLn(s string) {
	if s[len(s)-1] != '\n' {
		s = s[:] + "\n"
	}
	Print(s)
}

func Split(s string, sep string) []string {
	var result []string

	var i int = 0
	for i+len(sep) < len(s) {
		if s[i:i+len(sep)] == sep {
			if len(sep) == 0 {
				result = append(result, s[:i+1])
				s = s[i+1:]
			} else {
				result = append(result, s[:i])
				s = s[i+len(sep):]
			}
			i = 0
			continue
		}
		i++
	}
	if len(s[:]) > 0 {
		result = append(result, s[:])
	}
	if len(result) == 0 {
		result = append(result, "")
	}
	return result
}
