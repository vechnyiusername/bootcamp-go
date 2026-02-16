package bootcamp

// import "fmt"

func SlicePop(arr *[]int) int {
	if arr != nil && len(*arr) != 0 {
		slice := *arr
		ln := len(slice)
		forreturn := slice[ln-1]
		slice = slice[:ln-1]
		*arr = slice
		return forreturn
	} else {
		return 0
	}
}

// func main() {
// 	arr := []int{5, 10, 20}
// 	size := len(arr)

// 	for i := 0; i < size; i++ {
// 		deleted := SlicePop(&arr)
// 		fmt.Println(deleted)
// 	}
// 	// Output:
// 	// 20
// 	// 10
// 	// 5

// 	deleted := SlicePop(&arr)
// 	fmt.Println(deleted) // 0
// }
