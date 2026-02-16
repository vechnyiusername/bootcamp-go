package bootcamp

func ArraySetOne(arr *[20]int, idx int, val int) bool {
	if len(arr) > idx && idx > -1 {
		arr[idx] = val
		return true
	} else {
		return false
	}
}
