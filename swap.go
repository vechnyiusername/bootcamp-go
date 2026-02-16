package bootcamp

func Swap(a, b *int) {
	if a != nil && b != nil {
		temp := *a
		*a = *b
		*b = temp
	} else {
		a = a
		b = b
	}
}
