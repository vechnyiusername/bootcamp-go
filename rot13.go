package bootcamp

func Rot13(s string) string {
	result := ""
	for _, char := range s {
		var shifted rune
		if char >= 'a' && char <= 'z' {
			shifted = 'a' + (char-'a'+13)%26
		} else if char >= 'A' && char <= 'Z' {
			shifted = 'A' + (char-'A'+13)%26
		} else {
			shifted = char // Non-alphabetic characters remain unchanged
		}
		result += string(shifted)
	}
	return result
}
