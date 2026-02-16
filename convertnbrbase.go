package bootcamp

func ConvertNbrBase(n int, base string) string {
	// Validate the base
	if len(base) < 2 {
		return ""
	}

	baseSet := make(map[rune]struct{})
	for _, char := range base {
		if _, exists := baseSet[char]; exists {
			return "" // Duplicate character found
		}
		baseSet[char] = struct{}{}
	}

	if n < 0 {
		return "" // Negative numbers are not allowed
	}

	// Special case for zero
	if n == 0 {
		return ""
	}

	result := ""
	baseLen := len(base)

	// Convert n to the specified base
	for n > 0 {
		remainder := n % baseLen
		result = string(base[remainder]) + result
		n /= baseLen
	}

	return result
}
