package bootcamp

func ArrayEqual(arr1, arr2 *[20]int) bool {
	if arr1 != nil && arr2 != nil {
		if *arr1 == *arr2 {
			return true
		} else {
			return false
		}
	} else {
		return false
	}
}
