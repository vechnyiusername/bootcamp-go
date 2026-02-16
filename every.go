package bootcamp

// package main

// import "fmt"

func Every(arr []int, fn func(int) bool) bool {
	for _, el := range arr {
		if fn(el) == false {
			return fn(el)
		}
	}
	return true
}

// func main() {
// 	isEven := func(n int) bool {
// 		return n%2 == 0
// 	}

// 	result := Every([]int{2, 4, 6, 8}, isEven)
// 	fmt.Println(result) // true

// 	result = Every([]int{2, 4, 5, 8}, isEven)
// 	fmt.Println(result) // false
// }
