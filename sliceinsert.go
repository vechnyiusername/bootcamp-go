package bootcamp

func SliceInsert(arr *[]int, idx int, values ...int) bool {
	// if arr != nil && idx >= 0 && idx <= len(*arr) {
	// 	slice := *arr
	// 	if len(*arr) == 1 && idx == 0 {
	// 		slice1 := values
	// 		slice1 = append(slice1, slice...)
	// 		*arr = slice1
	// 		return true
	// 	} else if len(*arr) == 1 && idx == 1 {
	// 		slice = append(slice, values...)
	// 		*arr = slice
	// 		return true
	// 	} else if idx == len(*arr) {
	// 		slice = append(slice, values...)
	// 		*arr = slice
	// 		return true
	// 	} else if idx > 0 && idx < len(*arr) {
	// 		slice1 := make([]int, 0, len((*arr)+len(values)))
	// 		slice1 = append(slice1, (*arr)[:idx]...)
	// 		slice1 = append(slice1, values...)
	// 		slice1 = append(slice1, (*arr)[idx:]...)
	// 		*arr = slice
	// 		return true
	// 	} else {
	// 		return false
	// 	}

	// } else {
	// 	return false
	// }
	if idx < 0 || idx > len(*arr) {
		return false
	}
	slice1 := make([]int, 0, len(*arr)+len(values))
	slice1 = append(slice1, (*arr)[:idx]...)
	slice1 = append(slice1, values...)
	slice1 = append(slice1, (*arr)[idx:]...)
	*arr = slice1
	return true
}
