package bootcamp

func LastRune(s string) rune {
	if s == "" {
		return rune(0)
	} else {
		return rune(s[len(s)-1])
	}
}

// func main() {
// 	var text string
// 	ap.PutRune(LastRune("salem"))
// 	ap.PutRune(LastRune(text))
// 	ap.PutRune('\n')
// }
