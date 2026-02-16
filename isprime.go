package bootcamp

// import (
// 	"fmt"
// )

// IsPrime determines whether a given integer is a prime number.
func IsPrime(n int) bool {
	if n <= 1 {
		return false // Numbers less than or equal to 1 are not prime.
	}
	for i := 2; i*i <= n; i++ {
		if n%i == 0 {
			return false // Found a divisor, n is not prime.
		}
	}
	return true // No divisors found, n is prime.
}

// func main() {
// 	fmt.Println(IsPrime(11))  // true
// 	fmt.Println(IsPrime(4))   // false
// 	fmt.Println(IsPrime(-11)) // false
// }
