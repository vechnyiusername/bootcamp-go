package bootcamp

func Split(s string, sep string) []string {
	var result []string
	if sep == "" {
		for _, char := range s {
			result = append(result, string(char))
		}
		return result
	}

	start := 0
	for {
		index := indexOf(s, sep, start)
		if index == -1 {
			break
		}
		result = append(result, s[start:index])
		start = index + len(sep)
	}
	result = append(result, s[start:])

	return result
}

func indexOf(s, sep string, start int) int {
	if sep == "" {
		return -1
	}
	for i := start; i <= len(s)-len(sep); i++ {
		if s[i:i+len(sep)] == sep {
			return i
		}
	}
	return -1
}
