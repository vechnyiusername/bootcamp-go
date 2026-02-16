package bootcamp

func SliceTargetIndexes(arr []int, target int) []int {
	out := []int{}
	if &arr != nil {
		for i := 0; i < len(arr); i++ {
			if arr[i] == target {
				out = append(out, i)
			} else {
				continue
			}
		}
		return out
	} else {
		return out
	}
}
