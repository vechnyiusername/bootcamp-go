package bootcamp

func Replace(s string, old string, new string) string {
	if old == "" {
		return s
	}
	var result string
	start := 0
	for {
		index := indexOff(s, old, start)
		if index == -1 {
			break
		}
		result += s[start:index] + new
		start = index + len(old)
	}
	result += s[start:]

	return result
}

func indexOff(s, old string, start int) int {
	for i := start; i <= len(s)-len(old); i++ {
		if s[i:i+len(old)] == old {
			return i
		}
	}
	return -1
}
