package bootcamp

// import (
// 	"fmt"
// )

// RoundBrackets evaluates the validity of the order of round brackets '(' and ')' in a given string.
func RoundBrackets(s string) bool {
	balance := 0 // To track the balance of brackets

	if s == "" {
		return false
	}

	for _, char := range s {
		if char == '(' {
			balance++ // Increment for opening bracket
		} else if char == ')' {
			balance-- // Decrement for closing bracket
		}

		// If balance is negative, it means we have a closing bracket without a matching opening one
		if balance < 0 {
			return false
		}
	}

	// If balance is zero, all opening brackets have been matched with closing ones
	return balance == 0
}

// func main() {
// 	fmt.Println(RoundBrackets("()()()"))   // true
// 	fmt.Println(RoundBrackets("(salem)"))  // true
// 	fmt.Println(RoundBrackets(")(1)(f)(")) // false
// 	fmt.Println(RoundBrackets("))(()"))    // false
// 	fmt.Println(RoundBrackets(""))         // false
// }
