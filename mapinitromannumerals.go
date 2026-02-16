package bootcamp

// import "fmt"

func MapInitRomanNumerals() map[string]int {
	m := map[string]int{
		"I": 1,
		"V": 5,
		"X": 10,
		"L": 50,
		"C": 100,
		"D": 500,
		"M": 1000,
	}
	return m
}

// func main() {
// 	romanMap := MapInitRomanNumerals()
// 	fmt.Println(romanMap) // map[I:1 V:5 X:10 L:50 C:100 D:500 M:1000]
// }

// $ go run main.go
// map[I:1 V:5 X:10 L:50 C:100 D:500 M:1000]
// $
