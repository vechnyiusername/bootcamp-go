package bootcamp

func Atoi(s string) int {
	result := 0
	sign := 1
	startIndex := 0

	// Check for an optional sign
	if len(s) > 0 {
		if s[0] == '-' {
			sign = -1
			startIndex = 1
		} else if s[0] == '+' {
			startIndex = 1
		}
	}

	// Convert the characters to an integer
	for i := startIndex; i < len(s); i++ {
		char := s[i]
		if char < '0' || char > '9' {
			return 0 // Invalid character found
		}
		result = result*10 + int(char-'0')
	}

	return result * sign
}
