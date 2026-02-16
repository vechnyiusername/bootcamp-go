package bootcamp

func RunesLen(arr [20]rune) int {
	var sum int
	sum = 0
	for i := 0; i < len(arr); i++ {
		if arr[i] == rune(0) {
			return sum
		}
		sum++
	}
	return sum
}
