package bootcamp

// import "fmt"

func IsNumeric(s string) bool {
	if rune(s[0]) == 45 || rune(s[0]) == 43 {
		for i := 1; i < len(s); i++ {
			if rune(s[i]) < 48 || rune(s[i]) > 57 {
				return false
			}
		}
	} else {
		for i := 0; i < len(s); i++ {
			if rune(s[i]) < 48 || rune(s[i]) > 57 {
				return false
			}
		}
	}
	return true
}

// func main() {
// 	fmt.Println(IsNumeric("123"))     // true
// 	fmt.Println(IsNumeric("-123"))    // true
// 	fmt.Println(IsNumeric("+123"))    // true
// 	fmt.Println(IsNumeric("+-123"))   // false
// 	fmt.Println(IsNumeric(" 123"))    // false
// 	fmt.Println(IsNumeric("123 abc")) // false
// 	fmt.Println(IsNumeric("123abc"))  // false
// 	fmt.Println(IsNumeric("ab"))      // false
// }
