package bootcamp

// import (
// 	"fmt"
// )

// UniqCombN generates all unique n-character permutations of the input string.
func UniqCombN(characters string, n int) []string {
	// Check if the characters are unique
	charMap := make(map[rune]bool)
	for _, char := range characters {
		if charMap[char] {
			return []string{} // Return empty slice if characters are not unique
		}
		charMap[char] = true
	}

	// If the length of characters is less than n or n is less than 1, return empty slice
	if len(characters) < n || n < 1 {
		return []string{}
	}

	var permutations []string
	var generate func(current string, used map[rune]bool)

	generate = func(current string, used map[rune]bool) {
		if len(current) == n {
			permutations = append(permutations, current)
			return
		}
		for _, char := range characters {
			if !used[char] {
				used[char] = true
				generate(current+string(char), used)
				used[char] = false // Backtrack
			}
		}
	}

	generate("", make(map[rune]bool)) // Start generating permutations
	return permutations
}

// func main() {
// 	fmt.Println(UniqCombN("abc", 1)) // ["a", "b", "c"]
// 	fmt.Println(UniqCombN("abc", 2)) // ["ab", "ac", "ba", "bc", "ca", "cb"]
// 	fmt.Println(UniqCombN("ab", 2))  // ["ab", "ba"]
// 	fmt.Println(UniqCombN("a", 1))   // ["a"]
// 	fmt.Println(UniqCombN("ab", 3))  // []
// 	fmt.Println(UniqCombN("aa", 1))  // []
// }
