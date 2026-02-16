package bootcamp

// import "fmt"

func ToUpperr(s string) string {
	var result string
	for _, r := range s {
		if r >= 'a' && r <= 'z' {
			result += string(r - 32)
		} else {
			result += string(r)
		}
	}
	return result
}

func IsPalindromeWord(input string) bool {
	word := ToUpperr(input)
	if input == "" {
		return false
	}
	for i := 0; i < len(word)/2; i++ {
		if word[i] != word[len(word)-i-1] {
			return false
		}
	}
	return true
}

// func main() {
// 	fmt.Println(IsPalindromeWord("racecar")) // true
// 	fmt.Println(IsPalindromeWord("level"))   // true
// 	fmt.Println(IsPalindromeWord("salem"))   // false
// }
