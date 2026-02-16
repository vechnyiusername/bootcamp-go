package bootcamp

func SliceAppendN(n int) []int {
	slice := make([]int, 1)
	if n > 0 {
		for i := 1; i < n; i++ {
			slice = append(slice, i)
		}
		return slice
	} else {
		return nil
	}
}
