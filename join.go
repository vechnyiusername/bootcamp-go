package bootcamp

func Join(elements []string, sep string) string {
	if len(elements) == 0 {
		return ""
	}

	result := elements[0]
	for _, elem := range elements[1:] {
		result += sep + elem
	}
	return result
}
