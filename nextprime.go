package bootcamp

// import (
// 	"fmt"
// )

// IsPrime determines whether a given integer is a prime number.
func IsPrimee(n int) bool {
	if n <= 1 {
		return false
	}
	for i := 2; i*i <= n; i++ {
		if n%i == 0 {
			return false
		}
	}
	return true
}

// NextPrime finds the smallest prime number greater than a given integer.
func NextPrime(n int) int {
	if n < 2 {
		return 2 // Start checking from the first prime number, which is 2.
	}

	// Start checking from the next integer.
	candidate := n + 1
	for {
		if IsPrimee(candidate) {
			return candidate
		}
		candidate++
	}
}

// func main() {
// 	fmt.Println(NextPrime(10)) // 11
// 	fmt.Println(NextPrime(11)) // 13
// 	fmt.Println(NextPrime(-1)) // 2
// }
