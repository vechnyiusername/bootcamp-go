package bootcamp

func ArraySum(arr [20]int) int {
	var sum int
	sum = 0
	for i := 0; i < len(arr); i++ {
		sum += arr[i]
	}
	return sum
}
