package bootcamp

func SliceEqual(arr1, arr2 []int) bool {
	if &arr1 != nil && &arr2 != nil {
		var b bool = true
		if len(arr1) == len(arr2) {
			for i := 0; i < len(arr1); i++ {
				if arr1[i] != arr2[i] {
					b = false
					break
				} else {
					continue
				}
			}
			return b
		} else {
			return false
		}

	} else {
		return false
	}
}
