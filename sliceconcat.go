package bootcamp

func SliceConcat(slices ...[]int) []int {
	var out []int
	for _, arr := range slices {
		if arr != nil {
			for n := range arr {
				out = append(out, arr[n])
			}
		} else {
			continue
		}
	}
	return out
}
