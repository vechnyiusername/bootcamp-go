package bootcamp

// import (
// 	"fmt"
// )

// MagicGrowth2 returns all possible combinations of 2 different digits in ascending order.
func MagicGrowth2() []string {
	var combinations []string
	var combination string
	for i := 0; i <= 9; i++ {
		for j := i + 1; j <= 9; j++ {
			combination = string(rune(i+'0')) + string(rune(j+'0'))
			combinations = append(combinations, combination)
		}
	}

	return combinations
}

// func main() {
// 	fmt.Println(MagicGrowth2())
// }
