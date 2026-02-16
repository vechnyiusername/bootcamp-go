package bootcamp

func SliceUnion(slices ...[]int) []int {
	uniqueMap := make(map[int]bool)
	var result []int

	for _, slice := range slices {
		for _, value := range slice {
			if !uniqueMap[value] {
				uniqueMap[value] = true
				result = append(result, value)
			}
		}
	}

	return result
}
