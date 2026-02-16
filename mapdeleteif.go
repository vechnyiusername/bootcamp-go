package bootcamp

// package main

// import "fmt"

func MapDeleteIf(m map[string]int, fn func(int) bool) {
	for key := range m {
		if fn(m[key]) {
			delete(m, key)
		}
	}
}

// func main() {
// 	isEven := func(n int) bool {
// 		return n%2 == 0
// 	}

// 	m := map[string]int{
// 		"a": 1,
// 		"b": 2,
// 		"c": 3,
// 		"d": 4,
// 	}

// 	MapDeleteIf(m, isEven)
// 	fmt.Println(m) // map[a:1 c:3]
// }
