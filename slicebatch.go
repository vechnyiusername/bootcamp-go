package bootcamp

func SliceBatch(slice []int, size int) [][]int {
	if size <= 0 {
		return nil
	}

	nbatch := (len(slice) + size - 1) / size
	slices := make([][]int, nbatch)

	for i := 0; i < nbatch; i++ {
		start := i * size
		end := start + size
		if end > len(slice) {
			end = len(slice)
		}
		slices[i] = slice[start:end]
	}

	return slices
}
