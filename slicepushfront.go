package bootcamp

func SlicePushFront(arr *[]int, values ...int) {
	if arr != nil {
		*arr = append(values, *arr...)
	} else {
		arr = arr
	}
}
