package bootcamp

// import "fmt"

func MapValues(m map[string]int) []int {
	var num []int
	for key, val := range m {
		num = append(num, val)
		key = key
	}
	return num
}

// func main() {
// 	m := map[string]int{"one": 1, "two": 2, "three": 3}
// 	values := MapValues(m)
// 	fmt.Println(values) // [1 2 3]
// }
