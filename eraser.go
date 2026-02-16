package bootcamp

func Eraser(s string) string {
	i := 0
	for i < len(s) {
		if rune(s[i]) == '<' {
			if i == 0 {
				if i < len(s) {
					s = s[1:]
				} else {
					s = ""
				}
				continue
			}

			if i+1 < len(s) {
				s = s[:i-1] + s[i+1:]
				i--
			} else {
				s = s[:i-1]
			}
		} else {
			i++
		}
	}
	return s
}
