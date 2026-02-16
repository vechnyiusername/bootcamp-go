package bootcamp

// import "fmt"

func MapKeys(m map[string]int) []string {
	var num []string
	for key := range m {
		num = append(num, key)
	}
	return num
}

// func main() {
// 	m := map[string]int{"one": 1, "two": 2, "three": 3}
// 	keys := MapKeys(m)
// 	fmt.Println(keys) // [one two three]
// }
