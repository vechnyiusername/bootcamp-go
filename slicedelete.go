package bootcamp

func SliceDelete(arr *[]int, low, high int) bool {
	if arr != nil && low < high && high <= len(*arr) && low >= 0 {
		slice1 := make([]int, 0, len(*arr)-(high-low))
		slice1 = append(slice1, (*arr)[:low]...)
		slice1 = append(slice1, (*arr)[high:]...)
		*arr = slice1
		return true
	} else {
		return false
	}
}
