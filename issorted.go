package bootcamp

// package main

// import "fmt"

func IsSorted(arr []int, fn func(int, int) bool) bool {
	for i := 0; i < len(arr)-1; i++ {
		if !(fn(arr[i], arr[i+1])) {
			return fn(arr[i], arr[i+1])
		}
	}
	return true
}

// func main() {
// 	ascending := func(a, b int) bool {
// 		return a <= b
// 	}

// 	descending := func(a, b int) bool {
// 		return a >= b
// 	}

// 	result := IsSorted([]int{1, 2, 3, 4, 5}, ascending)
// 	fmt.Println(result) // true

// 	result = IsSorted([]int{5, 4, 3, 2, 1}, ascending)
// 	fmt.Println(result) // false

// 	result = IsSorted([]int{5, 4, 3, 2, 1}, descending)
// 	fmt.Println(result) // true

// 	result = IsSorted([]int{1, 3, 2, 4, 5}, descending)
// 	fmt.Println(result) // false
// }
