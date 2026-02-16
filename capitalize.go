package bootcamp

func Capitalize(s string) string {
	i := 0
	da := false
	var ka string = ""
	if len(s) > 1 {
	}
	for range s {
		if ('a' <= s[i] && 'z' >= s[i]) || ('A' <= s[i] && 'Z' >= s[i]) {
			if da == false {
				if 'a' <= s[i] && 'z' >= s[i] {
					ka += string(s[i] - 32)
					da = true
				} else {
					ka += string(s[i])
					da = true
				}
			} else {
				if 'a' <= s[i] && 'z' >= s[i] {
					ka += string(s[i])
				} else {
					ka += string(s[i] + 32)
				}
			}
		} else if s[i] == ' ' {
			ka += string(s[i])
			da = false
		} else {
			ka += string(s[i])
			da = true
		}
		i++
	}
	return ka
}
