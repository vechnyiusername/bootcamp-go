package bootcamp

func Concat(s ...string) string {
	var result string
	for _, str := range s {
		result += str
	}
	return result
}
