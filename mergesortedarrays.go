package bootcamp

// import "fmt"

func MergeSortedArrays(arr1, arr2 []int) []int {
	arr3 := []int{}
	arr3 = append(arr3, arr1...)
	arr3 = append(arr3, arr2...)
	n := len(arr3)
	for i := 0; i < n-1; i++ {
		for j := 0; j < n-i-1; j++ {
			if arr3[j] > arr3[j+1] {
				// Swap arr[j] and arr[j+1]
				arr3[j], arr3[j+1] = arr3[j+1], arr3[j]
			}
		}
	}
	return arr3
}

// func main() {
// 	arr1 := []int{1, 3, 5, 7}
// 	arr2 := []int{2, 4, 6, 8}
// 	result := MergeSortedArrays(arr1, arr2)
// 	fmt.Println(result) // [1 2 3 4 5 6 7 8]

// 	arr1 = []int{0, 2, 4}
// 	arr2 = []int{1, 3, 5}
// 	result = MergeSortedArrays(arr1, arr2)
// 	fmt.Println(result) // [0 1 2 3 4 5]

// 	arr1 = []int{10, 20, 30}
// 	arr2 = []int{5, 15, 25, 35}
// 	result = MergeSortedArrays(arr1, arr2)
// 	fmt.Println(result) // [5 10 15 20 25 30 35]
// }
