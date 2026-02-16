package bootcamp

// import (
//     "fmt"
// )

// MagicGrowthN returns all possible combinations of n different digits in ascending order.
func MagicGrowthN(n int) []string {
	if n < 1 || n > 10 {
		return []string{} // Return empty slice if n is out of bounds
	}

	var combinations []string
	var combination string
	digits := "0123456789"

	// Helper function to generate combinations
	var generate func(start int, depth int)
	generate = func(start int, depth int) {
		if depth == n {
			combinations = append(combinations, combination)
			return
		}
		for i := start; i < len(digits); i++ {
			combination += string(digits[i])
			generate(i+1, depth+1)                         // Move to the next digit
			combination = combination[:len(combination)-1] // Backtrack
		}
	}

	generate(0, 0) // Start generating combinations
	return combinations
}

// func main() {
//     fmt.Println(MagicGrowthN(1))  // ["1", "2", "3", "4", "5", "6", "7", "8", "9"]
//     fmt.Println(MagicGrowthN(2))  // ["01", "02", ... "08", "09", "12", "13", ... "78", "79", "89"]
//     fmt.Println(MagicGrowthN(3))  // ["012", "013", ... "089", "123", ... "678", "679", "789"]
//     fmt.Println(MagicGrowthN(9))  // ["012345678", "012345679", ..., "123456789"]
//     fmt.Println(MagicGrowthN(10)) // ["0123456789"]
// }
