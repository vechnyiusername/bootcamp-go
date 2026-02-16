package bootcamp

func ArraySlice(arr [20]int, low int, high int) []int {
	var sl []int
	if low < high && low < len(arr) && low >= 0 && high <= len(arr) && high >= 0 {
		sl = arr[low:high]
		return sl
	} else {
		return sl
	}
}
