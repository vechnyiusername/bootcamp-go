package bootcamp

func NthRune(s string, n int) rune {
	if n < len(s) && len(s) > 0 {
		if rune(s[n]) != ' ' {
			return rune(s[n])
		} else {
			return rune(0)
		}
	} else {
		return rune(0)
	}
}
