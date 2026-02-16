package bootcamp

// import (
//     "fmt"
// )

// UniqComb2 takes a string of unique characters and returns all unique two-character combinations.
func UniqComb2(characters string) []string {
	// Check if the characters are unique
	charMap := make(map[rune]bool)
	for _, char := range characters {
		if charMap[char] {
			return []string{} // Return empty slice if characters are not unique
		}
		charMap[char] = true
	}

	// If the length of characters is less than 2, return empty slice
	if len(characters) < 2 {
		return []string{}
	}

	var combinations []string

	// Generate unique combinations
	for i := 0; i < len(characters); i++ {
		for j := 0; j < len(characters); j++ {
			if i != j { // Ensure characters are distinct
				combinations = append(combinations, string(characters[i])+string(characters[j]))
			}
		}
	}

	return combinations
}

// func main() {
//     fmt.Println(UniqComb2("abc"))  // ["ab", "ac", "ba", "bc", "ca", "cb"]
//     fmt.Println(UniqComb2("ab"))   // ["ab", "ba"]
//     fmt.Println(UniqComb2("a"))    // []
//     fmt.Println(UniqComb2("aba"))  // []
// }
