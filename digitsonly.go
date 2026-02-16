package bootcamp

func DigitsOnly(s string) string {
	var result string
	for _, r := range s {
		if r >= '0' && r <= '9' {
			result += string(r)
		}
	}
	return result
}
