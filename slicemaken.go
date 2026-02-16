package bootcamp

func SliceMakeN(n int) []int {
	var arr []int
	if n > 0 {
		slice := make([]int, n)
		for i := 0; i < n; i++ {
			slice[i] = i
		}
		arr = slice
		return arr
	} else {
		return arr
	}
}
