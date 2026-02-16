package bootcamp

func IncrementIt(n *int) *int {
	if IsNil(n) == true {
		return n
	} else {
		*n = *n + 1
		return n
	}
}
