package bootcamp

func TestNthRune(fn func(s string, n int) rune) bool {
	testCases := []struct {
		s        string
		n        int
		expected rune
	}{
		{"hello", 1, 'h'}, // First rune
		{"hello", 3, 'l'}, // Middle rune
		{"hello", 6, -1},  // Out of bounds
		{"", 1, -1},       // Empty string
		{"world", 0, -1},  // Zero index (out of bounds)
	}

	// Run tests
	for _, tc := range testCases {
		result := fn(tc.s, tc.n)
		if result != tc.expected {
			return false
		}
	}

	return true
}
