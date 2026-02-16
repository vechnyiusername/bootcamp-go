package bootcamp

// import (
// 	"fmt"
// )

func RomanToInt(s string) int {
	romanMap := map[rune]int{
		'I': 1,
		'V': 5,
		'X': 10,
		'L': 50,
		'C': 100,
		'D': 500,
		'M': 1000,
	}

	total := 0
	prevValue := 0

	for i := len(s) - 1; i >= 0; i-- {
		current := romanMap[rune(s[i])]
		if current == 0 {
			// Invalid character
			return 0
		}

		// If the current value is less than the previous value, subtract it
		if current < prevValue {
			total -= current
		} else {
			// Otherwise, add it
			total += current
		}
		prevValue = current
	}

	return total
}

// func main() {
// 	fmt.Println(RomanToInt("III"))     // 3
// 	fmt.Println(RomanToInt("IV"))      // 4
// 	fmt.Println(RomanToInt("IX"))      // 9
// 	fmt.Println(RomanToInt("LVIII"))   // 58
// 	fmt.Println(RomanToInt("MCMXCIV")) // 1994
// 	fmt.Println(RomanToInt(""))        // 0
// 	fmt.Println(RomanToInt("salem"))   // 0
// }
