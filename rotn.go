package bootcamp

func RotN(s string, n int) string {
	result := ""
	for _, char := range s {
		var shifted rune
		if char >= 'a' && char <= 'z' {
			shifted = 'a' + (char-'a'+rune(n))%26
		} else if char >= 'A' && char <= 'Z' {
			shifted = 'A' + (char-'A'+rune(n))%26
		} else {
			shifted = char // Non-alphabetic characters remain unchanged
		}
		result += string(shifted)
	}
	return result
}
