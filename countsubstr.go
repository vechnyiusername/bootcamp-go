package bootcamp

func CountSubstr(s string, substr string) int {
	count := 0
	lenS := len(s)
	lenSubstr := len(substr)
	for i := 0; i <= lenS-lenSubstr; i++ {
		match := true
		for j := 0; j < lenSubstr; j++ {
			if s[i+j] != substr[j] {
				match = false
				break
			}
		}
		if match {
			count++
		}
	}

	return count
}
