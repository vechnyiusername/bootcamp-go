package bootcamp

// import "fmt"

func CountWords(s string) map[string]int {
	s = ToLower2(s)
	m := make(map[string]int)
	str := ""
	flag := 0
	for i := range s {
		if string(s[i]) >= "a" && string(s[i]) <= "z" {
			str += string(s[i])
			flag = 0
		} else {
			m[str]++
			str = ""
			flag = 1
		}
	}
	if flag == 0 {
		m[str]++
	}
	return m
}

func ToLower2(s string) string {
	var result string
	for _, r := range s {
		if r >= 'A' && r <= 'Z' {
			result += string(r + 32)
		} else {
			result += string(r)
		}
	}
	return result
}

// func main() {
// 	s := "The soup was stirred and stirred until thickened."
// 	wordCounts := CountWords(s)
// 	fmt.Println(wordCounts) // map[the:1 soup:1 was:1 and:1 stirred:2 until:1 thickened:1]
// }
