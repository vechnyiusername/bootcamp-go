package bootcamp

func Brackets(s string) bool {
	tmp := ""

	for _, c := range s {
		if c == '(' || c == '[' || c == '{' {
			tmp = tmp[:] + string(c)
		}
		if c == ')' || c == ']' || c == '}' {
			if len(tmp) < 1 {
				return false
			}
			if c-rune(tmp[len(tmp)-1]) > 3 {
				return false
			}
			tmp = tmp[:len(tmp)-1]
		}
	}
	return len(tmp) == 0
}
