package bootcamp

func Sqrt(x int) int {
	if x < 0 {
		return -1
	}

	// Use a simple iterative method to find the integer square root
	for i := 0; i*i <= x; i++ {
		if i*i == x {
			return i
		}
	}
	return -1
}

// func main() {
// 	fmt.Println(Sqrt(16))  // 4
// 	fmt.Println(Sqrt(1))   // 1
// 	fmt.Println(Sqrt(3))   // -1
// 	fmt.Println(Sqrt(-4))  // -1
// }
